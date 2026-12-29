"""Linux only. Compare disposable SQLite layouts with a trusted schema 16 vt."""
import argparse
from contextlib import closing
import hashlib
import itertools
import json
import multiprocessing
import os
from pathlib import Path
import platform
import resource
import sqlite3
import statistics
import subprocess
import tempfile
import time

from benchmark_history import SCALES, check, seed, validate, version

LAYOUTS = ("rowid", "covering", "clustered", "short")
KEY = "criterion_id, recorded_at DESC, id DESC"
EXTRA = ("revision, result, imported_from, failure_kind, profile, selector, "
         "scan_json, mutation_json, evidence_uid, exit_code, duration_ms")
DATABASE = ".veritrellis/state.db"
ORDERED = """SELECT id FROM verification_evidence WHERE criterion_id=1
             ORDER BY recorded_at DESC, id DESC"""


def configure(db, layout):
    version(db, 16)
    check(layout in LAYOUTS, "unknown layout")
    check(not db.execute("SELECT 1 FROM verification_evidence LIMIT 1").fetchone(), "nonempty fixture")
    if layout == "covering":
        db.execute("DROP INDEX verification_evidence_criterion_time")
        db.execute(f"CREATE INDEX verification_evidence_criterion_time ON verification_evidence({KEY}, {EXTRA})")
    if layout in ("clustered", "short"):
        ddl = db.execute("SELECT sql FROM sqlite_schema WHERE name='verification_evidence'").fetchone()[0]
        check(ddl.count("id INTEGER PRIMARY KEY") == 1 and ddl.endswith(")"), "unexpected table definition")
        # Only the fixture supplies explicit IDs. Production would need an allocator.
        ddl = ddl.replace("id INTEGER PRIMARY KEY", "id INTEGER NOT NULL UNIQUE")
        db.execute("DROP TABLE verification_evidence")
        key = KEY if layout == "clustered" else "criterion_id, id"
        db.execute(ddl[:-1] + f", PRIMARY KEY ({key})) WITHOUT ROWID")
        db.execute("CREATE UNIQUE INDEX verification_evidence_uid ON verification_evidence(evidence_uid)")


def write(root, layout, scale):
    path = root / DATABASE
    with closing(sqlite3.connect(path)) as db:
        configure(db, layout)
    elapsed = seed(path, *SCALES[scale], schema=16)
    return {"write_s": elapsed, "writer_peak_kib": resource.getrusage(resource.RUSAGE_SELF).ru_maxrss,
            "bytes": path.stat().st_size}


def inspect(root, scale):
    path = root / DATABASE
    validate(path, 16, *SCALES[scale])
    with closing(sqlite3.connect(path)) as db:
        check(db.execute("PRAGMA integrity_check").fetchall() == [("ok",)], "integrity check failed")
        check(db.execute("PRAGMA foreign_key_check").fetchone() is None, "foreign key check failed")
        plan = db.execute(f"""EXPLAIN QUERY PLAN SELECT c.external_id, e.id, e.recorded_at, {EXTRA}
                            FROM criterion c JOIN verification_evidence e ON c.id=e.criterion_id
                            WHERE c.requirement_id=1""")
        history_plan = [row[3] for row in plan]
        ordered = db.execute("EXPLAIN QUERY PLAN " + ORDERED)
        return {"history": history_plan, "ordered": [row[3] for row in ordered]}


def ordered_reads(root, scale):
    checks, runs = SCALES[scale]
    expected = [(1 + i * checks,) for i in reversed(range(runs))]
    with closing(sqlite3.connect(root / DATABASE)) as db:
        check(db.execute(ORDERED).fetchall() == expected, "wrong chronological order")
        samples = []
        for _ in range(25):
            start = time.perf_counter()
            rows = db.execute(ORDERED).fetchall()
            samples.append(1000 * (time.perf_counter() - start))
            check(rows == expected, "wrong chronological order")
    return statistics.median(samples)


def read(vt, root, cold):
    if cold:
        with (root / DATABASE).open("rb") as f:
            os.posix_fadvise(f.fileno(), 0, 0, os.POSIX_FADV_DONTNEED)
    start = time.perf_counter()
    output = subprocess.check_output([vt, "history", "--format", "json", "BEN-1"], cwd=root)
    return output, (time.perf_counter() - start) * 1000


def reader_peak(vt, root, expected):
    output, _ = read(vt, root, True)
    check(output == expected, "reader history mismatch")
    return resource.getrusage(resource.RUSAGE_CHILDREN).ru_maxrss


def isolated(fn, *args):
    with multiprocessing.get_context("spawn").Pool(1) as pool:
        return pool.apply(fn, args)


def measure(vt, scale, finalists=False):
    layouts = ("rowid", "short") if finalists else LAYOUTS
    results = {}
    with tempfile.TemporaryDirectory() as tmp:
        base = Path(tmp)
        for layout in layouts:
            root = base / layout
            root.mkdir()
            subprocess.run(["git", "init", "-q"], cwd=root, check=True)
            subprocess.run([vt, "init"], cwd=root, stdout=subprocess.DEVNULL, check=True)
            results[layout] = isolated(write, root, layout, scale)
        expected, _ = read(vt, base / "rowid", False)
        check(len(json.loads(expected)["entries"]) == 2 * SCALES[scale][1], "wrong attempt count")
        for layout, data in results.items():
            data["plan"] = inspect(base / layout, scale)
            data["ordered_median_ms"] = ordered_reads(base / layout, scale)
            data["reader_peak_kib"] = isolated(reader_peak, vt, base / layout, expected)
        for mode in ("cold", "warm"):
            for order in itertools.islice(itertools.cycle(itertools.permutations(layouts)), 24):
                for layout in order:
                    output, ms = read(vt, base / layout, mode == "cold")
                    check(output == expected, f"{layout} history mismatch")
                    results[layout].setdefault(mode + "_ms", []).append(ms)
            for data in results.values():
                data[mode + "_median_ms"] = statistics.median(data[mode + "_ms"])
    return {"scale": scale, "platform": platform.platform(), "sqlite": sqlite3.sqlite_version,
            "python": platform.python_version(), "vt_sha256": hashlib.sha256(vt.read_bytes()).hexdigest(),
            "layouts": results}


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("vt", type=Path)
    parser.add_argument("--scale", choices=SCALES, default="15k")
    parser.add_argument("--finalists", action="store_true", help="compare only rowid and short")
    args = parser.parse_args()
    print(json.dumps(measure(args.vt.resolve(strict=True), args.scale, args.finalists), indent=2))
