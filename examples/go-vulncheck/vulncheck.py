"""Run a pinned govulncheck offline against a Go module and normalize its report.

The vulnerability database is built for each run from the OSV records committed
under advisories/, so results do not change when the public database does.
govulncheck itself is pinned by tools/go.mod and tools/go.sum.
"""
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import tempfile

SCANNER_VERSION = "v1.11.0"
HERE = Path(__file__).resolve().parent
ADVISORIES = HERE / "advisories"
TOOLS = HERE / "tools"


def build_database(advisories, target):
    """Write the vulnerability database layout govulncheck reads with -db file://.

    Returns the database's modified time, which govulncheck must echo back.
    """
    target = Path(target)
    (target / "ID").mkdir(parents=True)
    (target / "index").mkdir()
    modified, modules = None, {}
    for record in sorted(Path(advisories).glob("*.json")):
        entry = json.loads(record.read_bytes())
        if record.stem != entry["id"]:
            raise ValueError(f"{record.name} holds {entry['id']}")
        (target / "ID" / record.name).write_bytes(record.read_bytes())
        modified = max(modified or entry["modified"], entry["modified"])
        for affected in entry["affected"]:
            vuln = {"id": entry["id"], "modified": entry["modified"]}
            # govulncheck skips the record for module versions at or above
            # "fixed". Set it only when one range ends in a fix; otherwise every
            # version is checked against the record itself.
            ranges = affected["ranges"]
            if len(ranges) == 1 and "fixed" in ranges[0]["events"][-1]:
                vuln["fixed"] = ranges[0]["events"][-1]["fixed"]
            modules.setdefault(affected["package"]["name"], []).append(vuln)
    if modified is None:
        raise ValueError(f"no advisories in {advisories}")
    index = [{"path": path, "vulns": sorted(vulns, key=lambda v: v["id"])}
             for path, vulns in sorted(modules.items())]
    (target / "index" / "db.json").write_text(json.dumps({"modified": modified}))
    (target / "index" / "modules.json").write_text(json.dumps(index, sort_keys=True))
    return modified


def timestamp(value):
    """Spell an RFC 3339 UTC time the way Go prints it, without trailing zeros."""
    if not isinstance(value, str):
        return value
    value = re.sub(r"(\.\d*?)0+Z$", r"\1Z", value)
    return value.replace(".Z", "Z")


def messages(output):
    """Split govulncheck's stream of JSON objects."""
    decoder, position, result = json.JSONDecoder(), 0, []
    while True:
        while position < len(output) and output[position].isspace():
            position += 1
        if position == len(output):
            return result
        message, position = decoder.raw_decode(output, position)
        if not isinstance(message, dict) or len(message) != 1:
            raise ValueError("unexpected govulncheck message")
        result.append(message)


def module_path(directory):
    match = re.search(r"^module\s+(\S+)", (Path(directory) / "go.mod").read_text(), re.M)
    if not match:
        raise ValueError(f"no module path in {directory}/go.mod")
    return match.group(1)


def normalize(code, output, module, db_modified):
    """Validate the scanner's exit code and JSON, then keep only policy fields."""
    if code != 0:
        raise RuntimeError(f"govulncheck exited {code}")
    stream = messages(output)
    configs = [m["config"] for m in stream if "config" in m]
    if len(configs) != 1:
        raise ValueError("expected one config message")
    config = configs[0]
    expected = {"scanner_name": "govulncheck", "scanner_version": SCANNER_VERSION,
                "scan_level": "symbol", "scan_mode": "source"}
    for key, value in expected.items():
        if config.get(key) != value:
            raise ValueError(f"{key} is {config.get(key)!r}, expected {value!r}")
    # An empty or unreadable database directory scans as clean, so require the
    # database govulncheck read to be the one built from the committed records.
    if db_modified is None or timestamp(config.get("db_last_modified")) != timestamp(db_modified):
        raise ValueError(f"database modified {config.get('db_last_modified')!r}, expected {db_modified!r}")
    sboms = [m["SBOM"] for m in stream if "SBOM" in m]
    roots = sboms[0].get("roots") if len(sboms) == 1 else None
    if not roots or any(r != module and not r.startswith(module + "/") for r in roots):
        raise ValueError(f"{module} was not scanned")
    versions = {m["path"]: m.get("version") for m in sboms[0]["modules"]}
    if module not in versions:
        raise ValueError(f"{module} is missing from the scanned modules")
    packages = [{"name": path, "version": version} for path, version in sorted(versions.items())
                if path != module and path != "stdlib"]
    advisories = {m["osv"]["id"] for m in stream if "osv" in m}
    findings, reached = [], set()
    for message in stream:
        if "finding" not in message:
            continue
        finding = message["finding"]
        advisory, trace = finding.get("osv"), finding.get("trace") or []
        if advisory not in advisories:
            raise ValueError(f"finding for unknown advisory {advisory!r}")
        if not trace:
            raise ValueError(f"{advisory} finding has no trace")
        vulnerable = trace[0]
        name, version = vulnerable.get("module"), vulnerable.get("version")
        if not name or not version or versions.get(name) != version:
            raise ValueError(f"{advisory} names a module that was not scanned")
        reached.add(advisory)
        if not vulnerable.get("function"):
            continue  # module or package level: required or imported, but not called
        symbol = vulnerable["package"] + "." + vulnerable["function"]
        if vulnerable.get("receiver"):
            symbol = vulnerable["package"] + "." + vulnerable["receiver"].lstrip("*") + "." + vulnerable["function"]
        caller = trace[-1]
        item = {"name": name, "version": version, "advisory": advisory,
                "fixed": finding.get("fixed_version") or None, "symbol": symbol,
                "caller": f"{caller.get('package')}.{caller.get('function')}"}
        if item not in findings:
            findings.append(item)
    return {"complete": True, "scanner": f"govulncheck {SCANNER_VERSION}", "module": module,
            "packages": packages, "findings": findings,
            "not_called": sorted(reached - {f["advisory"] for f in findings})}


def scan(directory, advisories=ADVISORIES):
    """Scan the Go module in directory; advisories=None runs without a database."""
    directory = Path(directory).resolve()
    module = module_path(directory)
    env = dict(os.environ, GOFLAGS="-mod=readonly")
    with tempfile.TemporaryDirectory(prefix="vt-govulncheck-") as temp:
        database = Path(temp) / "db"
        modified = build_database(advisories, database) if advisories is not None else None
        result = subprocess.run(
            ["go", "-C", str(TOOLS), "tool", "govulncheck", "-db", database.as_uri(),
             "-format", "json", "-C", str(directory), "./..."],
            capture_output=True, text=True, env=env, timeout=600)
    if result.returncode:
        reason = (result.stderr.strip().splitlines() or ["no diagnostic"])[-1]
        raise RuntimeError(f"govulncheck exited {result.returncode}: {reason}")
    return normalize(result.returncode, result.stdout, module, modified)


if __name__ == "__main__":
    print(json.dumps(scan(sys.argv[1]), indent=2))
