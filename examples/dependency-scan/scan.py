"""Run a pinned OSV-Scanner offline against a committed lockfile and normalize its report.

The advisory database is built from the OSV records committed under advisories/,
so results do not change when the public database does.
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
LEVELS = ("low", "moderate", "high", "critical")
ADVISORIES = Path(__file__).resolve().parent / "advisories"


def scanner():
    """Locate osv-scanner on PATH or in the default go install directory."""
    found = shutil.which("osv-scanner")
    if found:
        return found
    name = "osv-scanner.exe" if os.name == "nt" else "osv-scanner"
    candidate = Path.home() / "go" / "bin" / name
    if candidate.is_file():
        return str(candidate)
    raise RuntimeError(f"osv-scanner {SCANNER_VERSION} is not installed")


def check_version(binary):
    result = subprocess.run([binary, "--version"], capture_output=True, text=True, timeout=30)
    first = (result.stdout.splitlines() or [""])[0].strip()
    if result.returncode or first != f"osv-scanner version: {SCANNER_VERSION}":
        raise RuntimeError(f"expected osv-scanner {SCANNER_VERSION}, found {first or 'no version'}")


def build_database(advisories, target):
    """Write one deterministic all.zip per ecosystem directory, in the 2.8.0 cache layout."""
    base = Path(target) / "osv-scalibr"
    base.mkdir(parents=True, exist_ok=True)
    if advisories is None:
        return
    for ecosystem in sorted(p for p in Path(advisories).iterdir() if p.is_dir()):
        (base / ecosystem.name).mkdir()
        with zipfile.ZipFile(base / ecosystem.name / "all.zip", "w", zipfile.ZIP_DEFLATED) as archive:
            for record in sorted(ecosystem.glob("*.json")):
                info = zipfile.ZipInfo(record.name, date_time=(1980, 1, 1, 0, 0, 0))
                archive.writestr(info, record.read_bytes(), zipfile.ZIP_DEFLATED)


def normalize(code, output, lockfile):
    """Validate the scanner's exit code and JSON, then keep only policy fields."""
    if code not in (0, 1):
        raise RuntimeError(f"osv-scanner exited {code}")
    report = json.loads(output)
    results = report["results"]
    if not isinstance(results, list):
        raise ValueError("results is not a list")
    wanted = Path(lockfile).as_posix()
    sources = [r for r in results if r["source"]["type"] == "lockfile"
               and Path(r["source"]["path"]).as_posix().endswith(wanted)]
    if len(sources) != 1 or len(results) != 1:
        raise ValueError(f"{wanted} was not scanned")
    packages, findings = [], []
    for item in sources[0]["packages"]:
        package = item["package"]
        name, version = package["name"], package["version"]
        if not (isinstance(name, str) and name and isinstance(version, str) and version):
            raise ValueError("missing package identity")
        packages.append({"name": name, "version": version})
        for vulnerability in item.get("vulnerabilities") or []:
            advisory = vulnerability["id"]
            label = (vulnerability.get("database_specific") or {}).get("severity")
            severity = label.lower() if isinstance(label, str) else None
            if not isinstance(advisory, str) or not advisory:
                raise ValueError("missing advisory identifier")
            if severity not in LEVELS:
                raise ValueError(f"{advisory} has no GHSA severity")
            findings.append({"name": name, "version": version, "advisory": advisory, "severity": severity})
    if not packages:
        raise ValueError("no packages in scan")
    if (code == 1) != bool(findings):
        raise ValueError(f"exit code {code} disagrees with {len(findings)} findings")
    return {"complete": True, "scanner": f"osv-scanner {SCANNER_VERSION}", "lockfile": wanted,
            "packages": packages, "findings": findings}


def scan(lockfile, advisories=ADVISORIES):
    binary = scanner()
    check_version(binary)
    with tempfile.TemporaryDirectory(prefix="vt-osv-") as cache:
        build_database(advisories, cache)
        env = dict(os.environ, OSV_SCANNER_LOCAL_DB_CACHE_DIRECTORY=cache)
        result = subprocess.run(
            [binary, "scan", "source", "--offline", "--all-packages", "--format", "json", "-L", str(lockfile)],
            capture_output=True, text=True, env=env, timeout=120)
    if result.returncode not in (0, 1):
        reason = (result.stderr.strip().splitlines() or ["no diagnostic"])[-1]
        raise RuntimeError(f"osv-scanner exited {result.returncode}: {reason}")
    return normalize(result.returncode, result.stdout, lockfile)


if __name__ == "__main__":
    print(json.dumps(scan(sys.argv[1]), indent=2))
