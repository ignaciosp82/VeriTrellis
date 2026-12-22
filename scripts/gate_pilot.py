"""Exercise vt gate on disposable revisions of the downstream JS pilot."""
import json
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile


def pilot(binary, source, output):
    output.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory() as temp:
        root = Path(temp)
        for name in ("discount.mjs", "discount.test.mjs", "test-mappings.yaml", "veritrellis.toml"):
            shutil.copy2(source / name, root)
        shutil.copytree(source / "openspec", root / "openspec")
        shutil.copy2(Path(__file__).resolve().parents[1] / "examples/downstream-js/release.toml", root)

        def run(*args, expected=0):
            proc = subprocess.run(args, cwd=root, capture_output=True, text=True)
            if proc.returncode != expected:
                raise RuntimeError(f"{args} returned {proc.returncode}: {proc.stdout}{proc.stderr}")
            return proc.stdout.strip()

        def commit(message):
            run("git", "add", "discount.mjs")
            run("git", "-c", "user.name=ignaciosp82", "-c",
                "user.email=5981108+ignaciosp82@users.noreply.github.com",
                "-c", "commit.gpgsign=false", "commit", "-qm", message)
            return run("git", "rev-parse", "HEAD")

        def verify(expected):
            args = (binary, "verify", "--all")
            plan = json.loads(run(*args, "--dry-run", "--format", "json"))
            if len(plan["checks"]) != 1 or plan["checks"][0]["profile"] != "negative-discount":
                raise RuntimeError(plan)
            run(*args, "--approve", plan["approval"], expected=expected)

        def gate(name, code, base=None):
            args = [binary, "gate", "--policy", "release.toml", "--format", "json"]
            if base:
                args.extend(["--base", base])
            raw = run(*args, expected=code)
            (output / (name + ".json")).write_text(raw + "\n", encoding="utf-8")
            decision = json.loads(raw)
            compare = ["--base", base] if base else []
            report = json.loads(run(binary, "report", "--format", "json", *compare))
            directory = output / name
            run(binary, "badges", "--output", directory, "--policy", "release.toml",
                "--report-url", "report.html", *compare)
            (directory / "report.html").write_text(run(binary, "report", "--format", "html", *compare), encoding="utf-8")
            summary = report["summary"]
            values = {file.stem: json.loads(file.read_text())["message"] for file in directory.glob("*.json")}
            expected = {
                "verification": {"missing-base": "passing", "missing-head": "incomplete",
                                 "regression": "failing", "recovery": "passing"}[name],
                "requirements": f"{summary['requirement_states']['VERIFIED']}/1",
                "criteria": f"{summary['criterion_states']['VERIFIED']}/1",
                "direct-tests": f"{summary['direct_test_criteria'] * 100:.1f}%",
                "regressions": "unavailable" if name.startswith("missing") else str(summary["confirmed_regressions"]),
                "gate": decision["result"].lower(),
                "security": "unavailable",
                "mutation": "unavailable",
            }
            if values != expected:
                raise RuntimeError((name, values, expected))
            if decision["result"] != ("PASSED", "FAILED", "INDETERMINATE")[code]:
                raise RuntimeError(decision)
            print(name, decision["result"], flush=True)
            return [rule["observed"] for rule in decision["rules"]]

        run("git", "init", "-q")
        run("git", "config", "core.autocrlf", "false")
        run("git", "add", "-f", ".")
        base = commit("Passing discount")
        run(binary, "init")
        run(binary, "requirements", "import", "--apply")
        verify(0)
        gate("missing-base", 2)
        service = root / "discount.mjs"
        original = service.read_text()
        service.write_text(original.replace("discount < 0", "discount < -100"))
        broken = commit("Allow a negative discount")
        gate("missing-head", 2, base)
        verify(1)
        if gate("regression", 1, base) != [0, 1]:
            raise RuntimeError("expected one regression")
        service.write_text(original)
        commit("Restore validation")
        verify(0)
        if gate("recovery", 0, broken) != [100, 0]:
            raise RuntimeError("expected full recovery")


if __name__ == "__main__":
    if len(sys.argv) == 1:
        with tempfile.TemporaryDirectory() as output:
            pilot(Path(shutil.which("vt")), Path("examples/downstream-js"), Path(output))
    else:
        pilot(*(Path(arg).resolve() for arg in sys.argv[1:]))
