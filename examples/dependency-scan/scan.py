"""Offline exact-match scanner for the pilot's single flat npm dependency."""
import json
import sys
from pathlib import Path


def scan(catalog_path):
    lock = json.loads(Path("package-lock.json").read_text())
    packages = lock["packages"]
    if lock["lockfileVersion"] != 3 or len(packages) != 2:
        raise ValueError("expected one locked npm v3 dependency")
    ((name, version),) = packages[""]["dependencies"].items()
    if not name or not isinstance(version, str) or not version or packages["node_modules/" + name]["version"] != version:
        raise ValueError("inconsistent dependency version")
    catalog = json.loads(Path(catalog_path).read_text())
    if not isinstance(catalog, list) or not catalog:
        raise ValueError("missing pilot advisory catalog")
    findings = [item for item in catalog if item["name"] == name and item["version"] == version]
    return {"complete": True, "dependency": name, "version": version, "findings": findings}


if __name__ == "__main__":
    print(json.dumps(scan(sys.argv[1])))
