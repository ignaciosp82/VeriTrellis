"""Run the downstream CI helper on disposable revisions and compare job, gate JSON and gate badge."""
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

TEMPLATE = Path(__file__).resolve().parents[1] / "examples/downstream-js"
FILES = ("ci_verify.py", "discount.mjs", "discount.test.mjs", "release.toml", "test-mappings.yaml", "veritrellis.toml")


def pilot(binary):
    env = {**os.environ, "PATH": os.pathsep.join([str(binary.parent), os.environ.get("PATH", "")])}
    for name in ("GITHUB_EVENT_NAME", "GITHUB_STEP_SUMMARY", "CI_PIPELINE_SOURCE"):
        env.pop(name, None)
    with tempfile.TemporaryDirectory() as temp:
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

        def job(name, event, expected):
            shutil.rmtree(root / ".veritrellis", ignore_errors=True)
            directory = output / name
            directory.mkdir(parents=True)
            proc = subprocess.run([sys.executable, "-B", "ci_verify.py", "verify", "--directory", str(directory)],
                                  cwd=root, env={**env, "GITHUB_EVENT_NAME": event}, capture_output=True, text=True)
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
        job("first-commit", "push", "INDETERMINATE")
        service = root / "discount.mjs"
        original = service.read_text(encoding="utf-8")
        with (root / "discount.test.mjs").open("a", encoding="utf-8") as test:
            test.write("// Unrelated edit\n")
        commit("Passing change")
        job("passing-change", "pull_request", "PASSED")
        service.write_text(original.replace("discount < 0", "discount < -100"), encoding="utf-8")
        commit("Allow a negative discount")
        job("regression", "pull_request", "FAILED")
        service.write_text(original, encoding="utf-8")
        commit("Restore validation")
        job("recovery", "pull_request", "PASSED")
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
