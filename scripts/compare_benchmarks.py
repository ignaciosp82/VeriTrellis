"""Measure two trusted vt binaries on one Linux runner. Timing alerts are advisory."""

import argparse
import hashlib
import importlib.metadata
import json
import math
import os
from pathlib import Path
import platform
import statistics
import subprocess
import sys
import tempfile

SCRIPTS = Path(__file__).resolve().parent
REPEAT = 3
LAYOUTS = ("standalone", "grouped")
CACHES = ("cold", "warm")


def classify(base, head):
    for series in (base, head):
        if not isinstance(series, list) or len(series) != REPEAT or not all(
            type(x) in (float, int) and math.isfinite(x) and x > 0 for x in series
        ):
            return {"status": "inconclusive"}
    before, after = map(statistics.median, (base, head))
    noise = max(max(s) - min(s) for s in (base, head))
    limit = max(before * 0.10, noise)
    return {"status": "regression" if after > before + limit else "stable",
            "baseline": before, "candidate": after, "threshold_delta": limit,
            "change_percent": 100 * (after / before - 1)}


def compare(base, head):
    if any(not isinstance(run, dict) or not run.get("context") or
           not isinstance(run.get("samples"), dict) for run in (base, head)) or base["context"] != head["context"]:
        return {"status": "inconclusive", "reason": "missing or incompatible context"}
    keys = [f"{layout}_{cache}_s" for layout in LAYOUTS for cache in CACHES]
    keys += ["cold_ms", "warm_ms", "upgrade_ms"]
    metrics = {k: classify(base["samples"].get(k), head["samples"].get(k)) for k in keys}
    statuses = {m["status"] for m in metrics.values()}
    status = next(s for s in ("regression", "inconclusive", "stable") if s in statuses)
    return {"status": status, "metrics": metrics}


def digest(path):
    with path.open("rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


def measure(seed, binary, scale):
    with tempfile.TemporaryDirectory() as tmp:
        output = Path(tmp) / "group.json"
        subprocess.run([sys.executable, "-B", SCRIPTS / "benchmark_grouping.py", binary,
                        "--packages", "2", "--tests", "4", "--repeat", str(REPEAT),
                        "--output", output], check=True)
        group = json.loads(output.read_text())
    if not group.get("equivalence"):
        raise ValueError("missing grouping checks")
    history = [json.loads(subprocess.check_output(
        [sys.executable, "-B", SCRIPTS / "benchmark_history.py", seed, binary, "--scale", scale]
    )) for _ in range(REPEAT)]
    context = {k: group[k] for k in ("platform", "cpus", "python", "go", "runners")}
    context.update(scale=scale, machine=platform.machine(), seed=digest(seed),
                   runner=os.getenv("ImageVersion", "local"), sqlite=[h["sqlite"] for h in history],
                   packages=2, tests=4, pytest=importlib.metadata.version("pytest") if "pytest" in group["runners"] else None)
    samples = {}
    for row in group["measurements"]:
        name = f'{row["layout"]}_{row["cache"]}'
        context[name] = [row["checks"], row["commands"]]
        samples[name + "_s"] = row.get("samples_s")
    for key in ("cold_ms", "warm_ms"):
        samples[key] = [h["16"].get(key) for h in history]
    samples["upgrade_ms"] = [h.get("upgrade_ms") for h in history]
    return {"context": context, "binary_sha256": digest(binary), "samples": samples,
            "history": history, "grouping": group}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("seed", "baseline", "candidate", "output"):
        parser.add_argument(name, type=Path)
    parser.add_argument("--scale", choices=["15k", "1M", "20M"], default="15k")
    args = parser.parse_args()
    if args.output.exists():
        parser.error("choose a fresh output path")
    base, head = [measure(args.seed.resolve(), binary.resolve(), args.scale)
                  for binary in (args.baseline, args.candidate)]
    result = compare(base, head)
    report = {"version": 1, "baseline": base, "candidate": head, "comparison": result}
    report["revisions"] = {k: os.getenv(k) for k in ("SEED", "BASE", "GITHUB_SHA")}
    with args.output.open("x") as stream:
        json.dump(report, stream, indent=2, allow_nan=False)
    print(json.dumps(result, indent=2))
    if result["status"] != "stable":
        print("::warning::Benchmark comparison " + result["status"])


if __name__ == "__main__":
    main()
