"""Partition Go pprof samples for BenchmarkSnapshotReplay by call stack."""
from collections import Counter
import re
import subprocess
import sys


def stage(stack):
    if "project.readSnapshot" not in stack:
        return "outside snapshot"
    if "project.readHistoryHeader" in stack:
        return "header"
    scope = "links" if "project.validateCompactLinks" in stack else "records"
    if "sqlite.(*conn).step" in stack or "sqlite/lib.Xsqlite3_step" in stack:
        return scope + " SQLite step"
    if "database/sql.(*Rows).Scan" in stack or "sqlite.(*rows).ScanColumn" in stack:
        return scope + " column transfer"
    # pprof prints the leaf first. Exclude callers above this stage.
    boundary = "project.validateCompactLinks" if scope == "links" else "project.readSnapshot"
    if "database/sql." in stack.partition(boundary)[0]:
        return scope + " SQL overhead"
    if scope == "links":
        return "links Go validation"
    if "project.(*compactRead).restore" in stack:
        return "model reconstruction"
    return "record decoding and other"


def partition(traces):
    totals = Counter()
    for block in re.split(r"(?m)^-+\+-+$", traces)[1:]:
        if not block.strip():
            continue
        weight = re.search(r"(?m)^\s*([0-9.]+)ms\s+", block)
        if not weight:
            raise ValueError(f"unrecognized pprof sample {block[:100]!r}")
        totals[stage(block)] += float(weight[1])
    if not totals["records SQLite step"] or not totals["links SQLite step"]:
        raise ValueError("expected full compact snapshot CPU profile")
    return totals


if __name__ == "__main__":
    binary, cpu = sys.argv[1:]
    traces = subprocess.check_output(
        ["go", "tool", "pprof", "-traces", "-unit=ms", binary, cpu], text=True)
    samples = partition(traces)
    total = sum(samples.values())
    for name, value in samples.most_common():
        print(f"{name:28} {value:8.0f} ms  {100 * value / total:5.1f}%")
    print(f"Total sampled CPU {total:.0f} ms")
