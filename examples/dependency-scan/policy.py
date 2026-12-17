import json
from pathlib import Path
import time

import pytest

from scan import LEVELS, scan


THRESHOLD = "high"
# lockfile, advisory source, delay before scanning (seconds)
CASES = {
    "compliant": ("compliant/package-lock.json", "advisories", 0),
    "violation": ("violation/package-lock.json", "advisories", 0),
    "incomplete": ("violation/package-lock.json", None, 0),
    "timeout": ("violation/package-lock.json", "advisories", 60),
}


def violations(report, threshold):
    minimum = LEVELS.index(threshold)
    if report["complete"] is not True or not isinstance(report["findings"], list):
        raise ValueError("incomplete scan")
    if not isinstance(report["packages"], list) or not report["packages"]:
        raise ValueError("missing scanned packages")
    scanned = set()
    for package in report["packages"]:
        for field in ("name", "version"):
            if not isinstance(package[field], str) or not package[field].strip():
                raise ValueError("missing dependency identity")
        scanned.add((package["name"], package["version"]))
    rejected = []
    for item in report["findings"]:
        if (item["name"], item["version"]) not in scanned:
            raise ValueError("finding does not match a scanned dependency")
        if not isinstance(item["advisory"], str) or not item["advisory"].strip():
            raise ValueError("missing advisory identifier")
        if LEVELS.index(item["severity"]) >= minimum:
            rejected.append(item)
    return rejected


@pytest.fixture
def decision(request):
    case = request.param
    lockfile, advisories, delay = CASES[case]
    record = {"threshold": THRESHOLD, "lockfile": lockfile,
              "error": "scan did not finish before the profile timeout"}
    path = Path(".veritrellis", case + ".json")
    # Written first so a timed-out attempt still leaves a diagnostic.
    path.write_text(json.dumps(record, indent=2))
    try:
        time.sleep(delay)
        record["report"] = scan(lockfile, advisories)
        del record["error"]
        record["violations"] = violations(record["report"], THRESHOLD)
        return record["violations"]
    except Exception as error:
        record["error"] = str(error)
        raise
    finally:
        path.write_text(json.dumps(record, indent=2))


@pytest.mark.parametrize("decision", list(CASES), indirect=True)
def test_policy(decision):
    assert not decision, decision
