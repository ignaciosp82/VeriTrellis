"""Measure paired Linux runs of import, status and grouped verification (#213)."""

import argparse
import json
import os
from pathlib import Path
import platform
import re
import statistics
import subprocess
import tempfile
import time

from benchmark_grouping import Project, configurations, fixture, require


def measure(project, *args, expected_exit=0):
    with tempfile.TemporaryFile() as output:
        start = time.monotonic()
        with subprocess.Popen([project.binary, *args], cwd=project.root, env=project.env,
                              stdout=output, stderr=subprocess.STDOUT) as process:
            _, status, usage = os.wait4(process.pid, 0)
            elapsed = time.monotonic() - start
            process.returncode = os.waitstatus_to_exitcode(status)
        output.seek(0)
        text = output.read().decode()
    require(process.returncode == expected_exit, text[-2000:])
    return text, dict(elapsed_ms=elapsed * 1000, cpu_ms=(usage.ru_utime + usage.ru_stime) * 1000,
                      peak_mib=usage.ru_maxrss / 1024, commands=0)


def pair(vt, directory, rows):
    root = directory / "project"
    root.mkdir()
    checks, criteria = fixture(root, 2, 10, False, False)
    _, grouped, commands = configurations(checks)
    expected = {(criteria[s][1], s): [result] for _, s, result, _ in checks}
    (root / "veritrellis.toml").write_text(grouped, encoding="utf-8")
    (root / ".gitignore").write_text(".veritrellis/\n", encoding="utf-8")
    size = sum(p.stat().st_size for p in root.rglob("*") if p.is_file())
    project = Project(vt, root)
    project.env.update(GOCACHE=str(directory / "cache"), CGO_ENABLED="0")
    project.git("init", "--quiet")
    project.commit("Fixture")
    project.vt("init")
    for state in ("cold", "warm"):
        _, row = measure(project, "requirements", "import", "--apply")
        rows["import", state].append(row)
        plan = project.preview("--all")
        require(sorted((c["criterion"], c["selector"]) for c in plan["checks"]) == sorted(expected),
                "unexpected import")
    first, row = measure(project, "status")
    rows["status", "cold"].append(row)
    second, row = measure(project, "status")
    rows["status", "warm"].append(row)
    require(first == second and all(owner in first for owner, _ in criteria.values()), "status mismatch")
    for state in ("cold", "warm"):
        approval = project.preview("--all")["approval"]
        text, row = measure(project, "verify", "--all", "--approve", approval, expected_exit=1)
        match = re.search(r"Ran (\d+) distinct check commands? for (\d+) checks?", text)
        require(match and tuple(map(int, match.groups())) == (commands, len(expected)), text[-1000:])
        row["commands"] = commands
        rows["verify", state].append(row)
        require(project.results() == expected, "grouped results differ")
    return dict(bytes=size, checks=len(checks), requirements=len(set(c[0] for c in criteria.values())))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("vt", type=Path)
    args = parser.parse_args()
    vt = args.vt.resolve(strict=True)
    rows = {(op, state): [] for op in ("import", "status", "verify") for state in ("cold", "warm")}
    build = subprocess.check_output(["go", "version", "-m", vt], text=True).splitlines()
    quota = Path("/sys/fs/cgroup/cpu.max")
    report = dict(platform=platform.platform(), python=platform.python_version(),
                  cpus=len(os.sched_getaffinity(0)), cpu_max=quota.read_text().strip() if quota.exists() else None,
                  cpu=next((line.split(":", 1)[1].strip() for line in Path("/proc/cpuinfo").read_text().splitlines()
                            if line.startswith("model name")), platform.machine()),
                  go=subprocess.check_output(["go", "version"], text=True).strip(),
                  git=subprocess.check_output(["git", "--version"], text=True).strip(),
                  vt=[line.strip() for line in build if "vcs." in line or line.startswith("\tmod\t")])
    for _ in range(5):
        with tempfile.TemporaryDirectory() as directory:
            report["fixture"] = pair(vt, Path(directory), rows)
    for (op, state), samples in rows.items():
        summary = {}
        for metric in samples[0]:
            values = [sample[metric] for sample in samples]
            summary[metric] = [round(f(values), 3) for f in (min, statistics.median, max)]
        report[f"{op}_{state}"] = dict(samples=samples, min_median_max=summary)
    print(json.dumps(report, indent=2))


if __name__ == "__main__":
    main()
