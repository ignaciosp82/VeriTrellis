"""Verify the dependency scan pilot with a real vt binary and OSV-Scanner in a disposable repository.

vt reads the scanner's JSON report itself (result_format = "osv-scanner"); this
harness only prepares the repository and the offline database, then checks the
evidence in vt.json.
"""
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import zipfile

SCANNER_VERSION = "2.8.0"
LODASH = {"package": "lodash", "version": "4.17.20", "advisory": "GHSA-35jh-r3h4-6jhm", "severity": "high"}
# profile: (result, expected scan summary or the start of its error)
CASES = {
    "compliant": ("PASSED", {"scanner": "osv-scanner", "minimum_severity": "high", "packages": 1,
                             "findings": [], "violations": 0}),
    "violation": ("FAILED", {"scanner": "osv-scanner", "minimum_severity": "high", "packages": 1,
                             "findings": [LODASH], "violations": 1}),
    "incomplete": ("ERROR", "osv-scanner exited 127"),
    "timeout": ("TIMEOUT", "the scan did not finish before the profile timeout"),
}


def scanner_environment():
    """Find osv-scanner on PATH or in the default go install directory and check its version."""
    env = dict(os.environ)
    go_bin = Path.home() / "go" / "bin"
    if not shutil.which("osv-scanner") and go_bin.is_dir():
        env["PATH"] = str(go_bin) + os.pathsep + env.get("PATH", "")
    binary = shutil.which("osv-scanner", path=env.get("PATH"))
    if not binary:
        raise RuntimeError(f"osv-scanner {SCANNER_VERSION} is not installed")
    result = subprocess.run([binary, "--version"], capture_output=True, text=True, timeout=30)
    first = (result.stdout.splitlines() or [""])[0].strip()
    if result.returncode or first != f"osv-scanner version: {SCANNER_VERSION}":
        raise RuntimeError(f"expected osv-scanner {SCANNER_VERSION}, found {first or 'no version'}")
    return env


def build_database(advisories, target):
    """Write one deterministic all.zip per ecosystem directory, in the 2.8.0 cache layout."""
    for ecosystem in sorted(p for p in Path(advisories).iterdir() if p.is_dir()):
        directory = Path(target) / "osv-scalibr" / ecosystem.name
        directory.mkdir(parents=True)
        with zipfile.ZipFile(directory / "all.zip", "w", zipfile.ZIP_DEFLATED) as archive:
            for record in sorted(ecosystem.glob("*.json")):
                info = zipfile.ZipInfo(record.name, date_time=(1980, 1, 1, 0, 0, 0))
                archive.writestr(info, record.read_bytes(), zipfile.ZIP_DEFLATED)


def run(binary, output):
    output.mkdir(parents=True, exist_ok=True)
    env = scanner_environment()
    source = Path(__file__).resolve().parent
    with tempfile.TemporaryDirectory() as temp:
        root = Path(temp) / "project"
        shutil.copytree(source, root, ignore=shutil.ignore_patterns("__pycache__", ".veritrellis", "osv-db", "missing-db"))
        spec = source.parents[1] / "openspec/specs/dependency-security"
        shutil.copytree(spec, root / "openspec/specs/dependency-security")

        def command(*args, check=True):
            result = subprocess.run(args, cwd=root, text=True, capture_output=True, env=env)
            if check and result.returncode:
                raise RuntimeError(result.stdout + result.stderr)
            return result.stdout

        command("git", "init", "-q")
        command("git", "config", "core.autocrlf", "false")
        with (root / ".git/info/exclude").open("a") as exclude:
            exclude.write("\n/osv-db/\n/missing-db/\n")
        command("git", "add", "-f", ".")
        command("git", "-c", "user.name=ignaciosp82", "-c",
                "user.email=5981108+ignaciosp82@users.noreply.github.com",
                "-c", "commit.gpgsign=false", "commit", "-qm", "Dependency pilot")
        build_database(root / "advisories", root / "osv-db")
        command(binary, "init")
        command(binary, "requirements", "import", "--apply")
        verify = (binary, "verify", "--all")
        plan = json.loads(command(*verify, "--dry-run", "--format", "json"))
        if plan["blocked"] or len(plan["checks"]) != len(CASES):
            raise RuntimeError(plan)
        print(command(*verify, "--approve", plan["approval"], check=False))
        report = command(binary, "report", "--format", "json")
        (output / "vt.json").write_text(report, encoding="utf-8")
        evidence = {e["profile"]: e for item in json.loads(report)["requirements"]
                    for criterion in item["criteria"] for e in criterion["evidence_history"]}
        for profile, (result, scan) in CASES.items():
            found = evidence.get(profile) or {}
            if found.get("result") != result or found.get("evidence_type") != "analysis":
                raise RuntimeError(f"{profile}: {found}")
            recorded = found.get("scan") or {}
            if isinstance(scan, str):
                if not recorded.get("error", "").startswith(scan) or recorded.get("findings") != []:
                    raise RuntimeError(f"{profile}: missing diagnostic in {recorded}")
            elif recorded != scan:
                raise RuntimeError(f"{profile}: {recorded}")


if __name__ == "__main__":
    run(Path(sys.argv[1]).resolve(), Path(sys.argv[2]).resolve())
