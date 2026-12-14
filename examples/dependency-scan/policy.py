import json
from pathlib import Path
import subprocess
import sys

import pytest


LEVELS = ("low", "moderate", "high", "critical")


def violations(report, threshold):
    minimum = LEVELS.index(threshold)
    if report["complete"] is not True or not isinstance(report["findings"], list):
        raise ValueError("incomplete scan")
    for field in ("dependency", "version"):
        if not isinstance(report[field], str) or not report[field].strip():
            raise ValueError("missing dependency identity")
    rejected = []
    for item in report["findings"]:
        if (item["name"], item["version"]) != (report["dependency"], report["version"]):
            raise ValueError("finding does not match scanned dependency")
        if not isinstance(item["advisory"], str) or not item["advisory"].strip():
            raise ValueError("missing advisory identifier")
        if LEVELS.index(item["severity"]) >= minimum:
            rejected.append(item)
    return rejected


@pytest.fixture
def decision(request):
    case = request.param
    record = {"threshold": "high"}
    try:
        catalog = "unaffected.json" if case == "compliant" else "advisories.json"
        result = subprocess.run([sys.executable, "-B", "scan.py", catalog], capture_output=True, text=True)
        if result.returncode:
            raise RuntimeError(result.stderr or f"scanner exited {result.returncode}")
        raw = Path("incomplete.json").read_text() if case == "incomplete" else result.stdout
        record["report"] = json.loads(raw)
        if case == "compliant" and record["report"] != json.loads(Path("compliant.json").read_text()):
            raise ValueError("unexpected clean report")
        record["violations"] = violations(record["report"], record["threshold"])
        return record["violations"]
    except Exception as error:
        record["error"] = str(error)
        raise
    finally:
        Path(".veritrellis", case + ".json").write_text(json.dumps(record, indent=2))


@pytest.mark.parametrize("decision", ["compliant", "violation", "incomplete"], indirect=True)
def test_policy(decision):
    assert not decision, decision
