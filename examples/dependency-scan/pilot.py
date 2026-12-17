"""Check the evidence recorded by a real vt binary in a disposable repository."""
import json
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

CASES = {"compliant": "PASSED", "violation": "FAILED", "incomplete": "ERROR", "timeout": "TIMEOUT"}


def run(binary, output):
    output.mkdir(parents=True, exist_ok=True)
    source = Path(__file__).resolve().parent
    with tempfile.TemporaryDirectory() as temp:
        root = Path(temp) / "project"
        shutil.copytree(source, root, ignore=shutil.ignore_patterns("__pycache__", ".veritrellis"))
        spec = source.parents[1] / "openspec/specs/dependency-security"
        shutil.copytree(spec, root / "openspec/specs/dependency-security")

        def command(*args, check=True):
            result = subprocess.run(args, cwd=root, text=True, capture_output=True)
            if check and result.returncode:
                raise RuntimeError(result.stdout + result.stderr)
            return result.stdout

        command("git", "init", "-q")
        command("git", "config", "core.autocrlf", "false")
        with (root / ".git/info/exclude").open("a") as exclude:
            for case in CASES:
                exclude.write(f"\n/.veritrellis/{case}.json\n")
        command("git", "add", "-f", ".")
        command("git", "-c", "user.name=ignaciosp82", "-c",
                "user.email=5981108+ignaciosp82@users.noreply.github.com",
                "-c", "commit.gpgsign=false", "commit", "-qm", "Dependency pilot")
        command(binary, "init")
        command(binary, "requirements", "import", "--apply")
        verify = (binary, "verify", "--all")
        plan = json.loads(command(*verify, "--dry-run", "--format", "json"))
        if plan["blocked"] or len(plan["checks"]) != len(CASES):
            raise RuntimeError(plan)
        print(command(*verify, "--approve", plan["approval"], check=False))
        report = command(binary, "report", "--format", "json")
        (output / "vt.json").write_text(report, encoding="utf-8")
        for case in CASES:
            shutil.copy2(root / ".veritrellis" / (case + ".json"), output)
        results = {e["profile"]: e["result"] for item in json.loads(report)["requirements"]
                   for criterion in item["criteria"] for check in criterion["checks"]
                   for e in check["evidence"]}
        if results != CASES:
            raise RuntimeError(results)
        compliant = json.loads((output / "compliant.json").read_text())["report"]
        if compliant != json.loads((root / "compliant.json").read_text()):
            raise RuntimeError(compliant)
        finding = json.loads((output / "violation.json").read_text())["violations"]
        if finding != json.loads((root / "expected-violation.json").read_text()):
            raise RuntimeError(finding)
        for case in ("incomplete", "timeout"):
            if not json.loads((output / (case + ".json")).read_text()).get("error"):
                raise RuntimeError("missing diagnostic for " + case)


if __name__ == "__main__":
    run(Path(sys.argv[1]).resolve(), Path(sys.argv[2]).resolve())
