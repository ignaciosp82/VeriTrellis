"""Compare five grouped writes per fresh process on Linux with v0.12.0."""
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile


def build(root, binary, tags=""):
    subprocess.run(["go", "test", "-buildvcs=false", "-tags=" + tags, "-c",
                    "-o", binary, "./internal/project"], cwd=root, check=True)


def main():
    os.environ["CGO_ENABLED"] = "0"
    os.environ.pop("VT_BENCH_HISTORY_EXPORT", None)
    with tempfile.TemporaryDirectory() as work:
        base = Path(work) / "base"
        base.mkdir()
        archive = Path(work) / "base.tar"
        subprocess.run(["git", "archive", "v0.12.0", "-o", archive], check=True)
        subprocess.run(["tar", "-xf", archive, "-C", base], check=True)
        project = Path("internal/project")
        shutil.copy(project / "history_group_memory_test.go", base / project)
        harness = base / project / "history_benchmark_test.go"
        marker = "must(db.Close())"
        source = harness.read_text()
        if source.count(marker) != 1:
            raise RuntimeError("unexpected baseline harness")
        harness.write_text(source.replace(marker, marker + """
    if checkGroupMemorySample(timer, root, runs, checks) { return }"""))
        build(base, Path(work) / "baseline")
        build(".", Path(work) / "candidate")
        build(".", Path(work) / "prototype", "vt_history17")
        for width in (512, 2000, 8000):
            for order in (("baseline", "candidate", "prototype"),
                          ("prototype", "candidate", "baseline"),
                          ("candidate", "baseline", "prototype")):
                for binary in order:
                    print(binary, width, flush=True)
                    subprocess.run([sys.executable, "-c", """
import resource, subprocess, sys
subprocess.run(sys.argv[1:], check=True)
print("Peak KiB", resource.getrusage(resource.RUSAGE_CHILDREN).ru_maxrss)
""", Path(work) / binary, "-test.run=^$",
                                    f"-test.bench=^BenchmarkHistoryGroupMemory$/^checks{width}$",
                                    "-test.benchtime=1x", "-test.benchmem"], check=True)


if __name__ == "__main__":
    main()
