"""Run the downstream CI helper on disposable revisions and compare job, gate JSON and gate badge."""
from concurrent.futures import ThreadPoolExecutor
import json
import os
import runpy
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

TEMPLATE = Path(__file__).resolve().parents[1] / "examples/downstream-js"
FILES = ("ci_verify.py", "local_verify.py", "discount.mjs", "discount.test.mjs", "release.toml", "test-mappings.yaml", "veritrellis.toml")


def pilot(binary):
    env = {**os.environ, "PATH": os.pathsep.join([str(binary.parent), os.environ.get("PATH", "")])}
    for name in ("GITHUB_EVENT_NAME", "GITHUB_STEP_SUMMARY", "CI_PIPELINE_SOURCE", "RUNNER_TEMP"):
        env.pop(name, None)
    with tempfile.TemporaryDirectory() as temp:
        # All workers observed the same latest run. None may reuse a
        # directory or replace a file occupying the next run number.
        reserve = runpy.run_path(str(TEMPLATE / "local_verify.py"))["reserve_run"]
        parent = Path(temp, "runs")
        parent.mkdir()
        (parent / "2").write_text("occupied", encoding="utf-8")
        with ThreadPoolExecutor(max_workers=4) as workers:
            outputs = list(workers.map(lambda _: reserve(parent, 0), range(4)))
        if set(outputs) != {parent / name for name in ("1", "3", "4", "5")} or not all(p.is_dir() for p in outputs):
            raise RuntimeError("colliding local replay reservations")
        if (parent / "2").read_text(encoding="utf-8") != "occupied":
            raise RuntimeError("local replay overwrote an existing file")

        root, output = Path(temp, "repo"), Path(temp, "out")
        root.mkdir()
        for name in FILES:
            shutil.copy2(TEMPLATE / name, root)
        shutil.copytree(TEMPLATE / "openspec", root / "openspec")

        def git(*args):
            subprocess.run(["git", *args], cwd=root, check=True, capture_output=True)

        def commit(message):
            git("add", "--", *FILES, "openspec")
            git("-c", "user.name=ignaciosp82", "-c", "user.email=5981108+ignaciosp82@users.noreply.github.com",
                "-c", "commit.gpgsign=false", "commit", "-qm", message)

        def checkout():
            return tuple(subprocess.check_output(["git", *args], cwd=root, text=True).strip()
                         for args in (("rev-parse", "HEAD"), ("branch", "--show-current")))

        def reject_summary():
            proc = subprocess.run([sys.executable, "-B", "local_verify.py", "summary"],
                                  cwd=root, env=env, capture_output=True, text=True)
            if proc.returncode == 0 or "Decision:" in proc.stdout or "Traceback" in proc.stderr:
                raise RuntimeError(f"accepted incomplete replay or crashed: {proc.stdout}{proc.stderr}")

        def job(name, event, expected, local_run=None):
            if not local_run:
                shutil.rmtree(root / ".veritrellis", ignore_errors=True)
            before = checkout()
            directory = root / ".git/vt-reports" / before[0] / str(local_run) if local_run else output / name
            options = [] if local_run else ["--directory", str(directory)]
            if not local_run:
                directory.mkdir(parents=True)
            helper = [sys.executable, "-B", "local_verify.py" if local_run else "ci_verify.py"]
            proc = subprocess.run([*helper, "verify", *options],
                                  cwd=root, env={**env, "GITHUB_EVENT_NAME": event}, capture_output=True, text=True)
            if local_run and checkout() != before:
                raise RuntimeError(f"{name}: checkout changed from {before} to {checkout()}")
            if local_run:
                subprocess.run([*helper, "summary"], cwd=root, env=env, capture_output=True, check=True)
                if f"Decision: **{expected}**" not in (directory / "vt-summary.md").read_text(encoding="utf-8"):
                    raise RuntimeError("local summary disagrees with gate")
            if not (directory / "vt-gate.json").is_file():
                raise RuntimeError(f"{name}: no gate decision\n{proc.stdout}{proc.stderr}")
            gate = json.loads((directory / "vt-gate.json").read_text(encoding="utf-8"))["result"]
            badge = json.loads((directory / "vt-badges/gate.json").read_text(encoding="utf-8"))["message"]
            observed = ("success" if proc.returncode == 0 else "failure", gate, badge)
            wanted = ("success" if expected == "PASSED" else "failure", expected, expected.lower())
            if observed != wanted:
                raise RuntimeError(f"{name}: expected {wanted}, observed {observed}\n{proc.stdout}{proc.stderr}")
            print(name, *observed, flush=True)

        git("init", "-q")
        git("config", "core.autocrlf", "false")
        commit("Passing discount")
        job("local-first", "push", "INDETERMINATE", local_run=1)
        job("first-commit", "push", "INDETERMINATE")
        service = root / "discount.mjs"
        original = service.read_text(encoding="utf-8")
        with (root / "discount.test.mjs").open("a", encoding="utf-8") as test:
            test.write("// Unrelated edit\n")
        commit("Passing change")
        state = root / ".veritrellis/state.db"
        original_state = state.read_bytes()
        job("local", "push", "PASSED", local_run=1)
        reports = root / ".git/vt-reports" / checkout()[0]
        partial = reports / "2"
        partial.mkdir()
        shutil.copyfile(reports / "1/vt-gate.json", partial / "vt-gate.json")
        reject_summary()
        job("local-repeat", "push", "PASSED", local_run=3)
        latest = reports / "3"
        for path, replacement in (("vt-report.json", "{}"), ("vt-gate.json", "{"),
                                  ("vt-badges/gate.json", '{"message":"failed"}'), ("vt-report.html", "")):
            artifact = latest / path
            original_bytes = artifact.read_bytes()
            artifact.write_text(replacement, encoding="utf-8")
            reject_summary()
            artifact.write_bytes(original_bytes)
        if state.read_bytes() != original_state:
            raise RuntimeError("local replay modified the existing database")
        job("passing-change", "pull_request", "PASSED")
        service.write_text(original.replace("discount < 0", "discount < -100"), encoding="utf-8")
        commit("Allow a negative discount")
        job("local-regression", "push", "FAILED", local_run=1)
        job("regression", "pull_request", "FAILED")
        service.write_text(original, encoding="utf-8")
        commit("Restore validation")
        job("recovery", "pull_request", "PASSED")
        git("switch", "--detach", "HEAD")
        job("local-detached", "push", "PASSED", local_run=1)
        job("push", "push", "PASSED")
        config = root / "veritrellis.toml"
        settings = config.read_text(encoding="utf-8")
        config.write_text(settings + '\n[storage]\ndatabase = ".veritrellis/other.db"\n', encoding="utf-8")
        commit("Move the database")
        config.write_text(settings, encoding="utf-8")
        commit("Restore the database")
        job("missing-baseline", "pull_request", "INDETERMINATE")


if __name__ == "__main__":
    pilot(Path(sys.argv[1] if len(sys.argv) > 1 else shutil.which("vt")).resolve())
