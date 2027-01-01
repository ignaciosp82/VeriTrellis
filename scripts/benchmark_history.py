"""Measure legacy SQLite evidence before and after a real vt upgrade (Linux)."""
import argparse
from datetime import datetime, timezone
from contextlib import closing
import json
import os
import platform
from pathlib import Path
import resource
import sqlite3
import statistics
import subprocess
import tempfile
import time

SCALES = {"15k": (150, 100), "1M": (2000, 500), "20M": (20000, 1000)}
CLOCK = time.perf_counter


def check(ok, message):
    if not ok:
        raise ValueError(message)


def version(db, expected):
    check(db.execute("PRAGMA user_version").fetchone() == (expected,), "wrong schema")


def seed(path, checks, runs, schema=12):
    with closing(sqlite3.connect(path)) as db:
        version(db, schema)
        db.execute("PRAGMA foreign_keys=ON")
        db.execute("PRAGMA cache_size=-65536")
        db.executemany("""INSERT INTO requirement
            (id,source,source_key,external_id,title,body,line)
            VALUES (?1,'bench',?1,'BEN-'||?1,'Benchmark','',1)""",
                       ((i,) for i in range(1, checks + 1)))
        db.execute("""INSERT INTO criterion
            (id,requirement_id,source_key,external_id,title,body,line)
            SELECT id,id,id,external_id||'-01','Check','',1 FROM requirement""")
        db.commit()
        start = CLOCK()
        for run in range(runs):
            with db:
                db.execute("""INSERT INTO verification_evidence
                    (id,criterion_id,revision,selector,profile,plan_hash,environment_hash,
                     command_json,result,exit_code,duration_ms,recorded_at,evidence_uid)
                    SELECT ?1+id,id,printf('%040x',?2/2),'case-'||id,'bench','plan','env',
                    '["fixture"]',CASE (?2+id)%5 WHEN 0 THEN 'FAILED' WHEN 1 THEN 'ERROR'
                    WHEN 2 THEN 'SKIPPED' WHEN 3 THEN 'TIMEOUT' ELSE 'PASSED' END,
                    CASE WHEN (?2+id)%5=4 THEN 0 ELSE 1 END,?2+id,
                    strftime('%Y-%m-%dT%H:%M:%fZ',1600000000+?2,'unixepoch'),
                    printf('%032x',?1+id) FROM criterion""", (run * checks, run))
                db.execute("""INSERT INTO manual_evidence
                    (criterion_id,revision,context_hash,author,description,result,evidence_uid,recorded_at)
                    VALUES (1,printf('%040x',?1/2),'ctx','Reviewer','Review','PASSED',
                    printf('f%031x',?1+1),strftime('%Y-%m-%dT%H:%M:%fZ',1600000000+?1,'unixepoch'))""", (run,))
        return CLOCK() - start


def validate(path, schema, checks, runs):
    # Check every attempt against its deterministic generator, including identity.
    with closing(sqlite3.connect(path)) as db:
        version(db, schema)
        source = "verification_evidence" if schema == 12 else "history_automated"
        n, bad = db.execute(f"""SELECT count(*),sum(
            id NOT BETWEEN 1 AND ?2 OR criterion_id IS NOT (id-1)%?1+1 OR
            revision IS NOT printf('%040x',((id-1)/?1)/2) OR
            selector IS NOT ('case-'||criterion_id) OR profile IS NOT 'bench' OR
            plan_hash IS NOT 'plan' OR environment_hash IS NOT 'env' OR
            command_json IS NOT '["fixture"]' OR
            recorded_at IS NOT strftime('%Y-%m-%dT%H:%M:%fZ',1600000000+(id-1)/?1,'unixepoch') OR
            exit_code IS NOT CASE WHEN duration_ms%5=4 THEN 0 ELSE 1 END OR
            evidence_uid IS NOT printf('%032x',id) OR
            duration_ms IS NOT (id-1)/?1+criterion_id OR
            result IS NOT CASE duration_ms%5 WHEN 0 THEN 'FAILED' WHEN 1 THEN 'ERROR'
            WHEN 2 THEN 'SKIPPED' WHEN 3 THEN 'TIMEOUT' ELSE 'PASSED' END)
            FROM {source}""", (checks, checks*runs)).fetchone()
        check((n, bad) == (checks*runs, 0), "lost or changed outcomes")
        manual = "manual_evidence" if schema == 12 else "history_manual"
        reviews = db.execute(f"""SELECT id,criterion_id,revision,context_hash,
            author,description,result,evidence_uid,recorded_at FROM {manual} ORDER BY id""")
        expected = [(i+1, 1, f"{i//2:040x}", "ctx", "Reviewer", "Review", "PASSED",
                     f"f{i+1:031x}", datetime.fromtimestamp(1600000000+i, timezone.utc)
                     .strftime("%Y-%m-%dT%H:%M:%S.000Z")) for i in range(runs)]
        check(list(reviews) == expected, "lost or changed reviews")
        if schema == 16:
            for table in ("history_evidence_link", "history_compact_group", "history_compact_link"):
                check(db.execute(f"SELECT count(*) FROM {table}").fetchone() == (0,),
                      f"unexpected links for legacy evidence in {table}")


def paired_reads(root, reference, current, expected):
    """Alternate binaries on the same upgraded fixture, checking every response."""
    result = {"platform": platform.platform(), "cpus": os.cpu_count(),
              "python": platform.python_version()}
    path = root / ".veritrellis/state.db"
    for mode, repeats in (("cold", 12), ("warm", 20)):
        samples = {"reference": [], "current": []}
        builds = [("reference", reference), ("current", current)]
        for turn in range(repeats):
            for name, binary in (builds if turn % 2 == 0 else reversed(builds)):
                if mode == "cold":
                    with path.open("rb") as f:
                        os.posix_fadvise(f.fileno(), 0, 0, os.POSIX_FADV_DONTNEED)
                start = CLOCK()
                output = subprocess.check_output(
                    [binary, "history", "--format", "json", "BEN-1"], cwd=root)
                samples[name].append(1000 * (CLOCK() - start))
                check(json.loads(output) == expected, f"{name} history mismatch")
        result[mode] = {"samples_ms": samples,
                        "median_ms": {k: statistics.median(v) for k, v in samples.items()}}
    return result


def measure(base, head, scale, reference=None):
    checks, runs = SCALES[scale]
    with tempfile.TemporaryDirectory() as tmp:
        root = Path(tmp)
        path = root / ".veritrellis/state.db"

        def run(*cmd):
            return subprocess.check_output(cmd, cwd=root)

        run("git", "init", "-q")
        run(base, "init")
        result = dict(scale=scale, sqlite=sqlite3.sqlite_version,
                      seed_s=seed(path, checks, runs))
        baseline = None
        for schema, binary in [(12, base), (16, head)]:
            if schema == 16:
                start = CLOCK()
                run(head, "init")
                result["upgrade_ms"] = 1000 * (CLOCK() - start)
            validate(path, schema, checks, runs)
            with path.open("rb") as f:
                os.posix_fadvise(f.fileno(), 0, 0, os.POSIX_FADV_DONTNEED)
            samples = []
            for _ in range(6):
                start = CLOCK()
                output = run(binary, "history", "--format", "json", "BEN-1")
                samples.append(1000 * (CLOCK() - start))
                if baseline is None:
                    baseline = json.loads(output)
                    check(len(baseline["entries"]) == runs*2, "wrong attempt count")
                check(json.loads(output) == baseline, "CLI history mismatch")
            result[str(schema)] = dict(bytes=path.stat().st_size, cold_ms=samples[0],
                                       warm_ms=statistics.median(samples[1:]))
        if reference is not None:
            result["paired"] = paired_reads(root, reference, head, baseline)
        result["peak_kib"] = max(resource.getrusage(who).ru_maxrss for who in
                                 (resource.RUSAGE_SELF, resource.RUSAGE_CHILDREN))
        return result


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("baseline", type=Path)
    parser.add_argument("current", type=Path)
    parser.add_argument("--scale", choices=SCALES, default="15k")
    parser.add_argument("--reference", type=Path, help="also compare cold and warm reads against a schema 16 binary")
    args = parser.parse_args()
    print(json.dumps(measure(args.baseline.resolve(), args.current.resolve(), args.scale,
                             args.reference.resolve() if args.reference else None)))
