"""Compare two trusted vt builds reading disposable native benchmark files on Linux."""
import argparse
from contextlib import closing
import json
import os
from pathlib import Path
import platform
import sqlite3
import statistics
import subprocess
import time


def read(binary, root, cold):
    if cold:
        with (root / ".veritrellis/state.db").open("rb") as f:
            os.posix_fadvise(f.fileno(), 0, 0, os.POSIX_FADV_DONTNEED)
    start = time.perf_counter()
    output = subprocess.check_output([binary, "history", "--format", "json", "REQ"], cwd=root)
    return output, 1000 * (time.perf_counter() - start)


def normalized(output, runs):
    history = json.loads(output)
    entries = history["entries"]
    if len(entries) != 2 * runs:
        raise ValueError("incomplete requirement history")
    # Real timestamps differ across databases. Retain the order within each
    # stream, including evidence IDs, previous outcomes and attribution.
    keys = [(e["recorded_at"], e["kind"], e["evidence_id"]) for e in entries]
    if keys != sorted(keys):
        raise ValueError("history out of order")
    for entry in entries:
        del entry["recorded_at"]
    entries.sort(key=lambda e: e["kind"])
    for kind in ("automated", "manual"):
        outcomes = [e["result"] for e in entries if e["kind"] == kind]
        if outcomes != (["FAILED"] + ["PASSED"] * (runs - 1) if kind == "automated" else ["PASSED"] * runs):
            raise ValueError(f"unexpected {kind} history")
    return history


def compare(pairs, runs):
    expected = []
    layouts = ((0x5654524C, 16, 0), (0x56545031, 17, 1))
    for (binary, root), identity in zip(pairs, layouts, strict=True):
        path = root / ".veritrellis/state.db"
        with closing(sqlite3.connect(path.as_uri() + "?mode=ro", uri=True)) as db:
            actual = db.execute("""SELECT application_id, user_version, wr
                                   FROM pragma_application_id, pragma_user_version, pragma_table_list
                                   WHERE schema='main' AND name='verification_evidence'""").fetchone()
            if actual != identity:
                raise ValueError(f"expected layout {identity}, found {actual}")
            total = runs * {100: 100, 500: 2000}[runs]
            if db.execute("SELECT count(*) FROM history_compact_link").fetchone() != (total,):
                raise ValueError("unexpected compact evidence count")
            if db.execute("PRAGMA integrity_check").fetchall() != [("ok",)] or db.execute("PRAGMA foreign_key_check").fetchone():
                raise ValueError("invalid native database")
        expected.append(read(binary, root, False)[0])
    if normalized(expected[0], runs) != normalized(expected[1], runs):
        raise ValueError("native histories disagree")
    report = {"runs": runs, "platform": platform.platform(), "python": platform.python_version()}
    for mode, repeats in (("cold", 12), ("warm", 20)):
        samples = [[], []]
        for turn in range(repeats):
            for i in (turn % 2, 1 - turn % 2):
                output, ms = read(*pairs[i], mode == "cold")
                if output != expected[i]:
                    raise ValueError("unstable history")
                samples[i].append(ms)
        report[mode] = {"median_ms": list(map(statistics.median, samples)), "samples_ms": samples}
    return report


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("vt16", "root16", "vt17", "root17"):
        parser.add_argument(name, type=Path)
    parser.add_argument("--runs", type=int, choices=(100, 500), required=True)
    args = parser.parse_args()
    print(json.dumps(compare([(args.vt16.resolve(), args.root16.resolve()),
                              (args.vt17.resolve(), args.root17.resolve())], args.runs), indent=2))
