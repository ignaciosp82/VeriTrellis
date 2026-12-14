"""Run three controlled mutations of the health service in disposable copies."""

import json
from pathlib import Path
import shutil
import subprocess
import sys
from tempfile import TemporaryDirectory

from contract_check import VIOLATION_PREFIX


ORIGINAL = 'return {"status": "ok", "version": "1.0.0"}'
MUTATIONS = (
    ("missing-version", 'return {"status": "ok"}'),
    ("different-version", 'return {"status": "ok", "version": "2.0.0"}'),
    ("handler-error", 'raise RuntimeError("mutation interrupted the handler")'),
)


def run_case(source, replacement=None):
    try:
        with TemporaryDirectory(prefix="vt-http-mutation-") as temporary:
            directory = Path(temporary)
            for name in ("service.py", "openapi.json", "contract_check.py"):
                shutil.copyfile(source / name, directory / name)
            if replacement is not None:
                service = directory / "service.py"
                text = service.read_text(encoding="utf-8")
                if text.count(ORIGINAL) != 1:
                    return "ERROR", "Expected exactly one mutation site in service.py."
                service.write_text(text.replace(ORIGINAL, replacement, 1), encoding="utf-8")
            result = subprocess.run([sys.executable, "-B", "contract_check.py"], cwd=directory,
                                    capture_output=True, encoding="utf-8", errors="replace", timeout=8)
    except subprocess.TimeoutExpired:
        return "ERROR", "The contract test timed out after 8 seconds."
    except OSError as error:
        return "ERROR", str(error)

    if result.returncode == 0:
        return "PASSED", result.stdout.strip()
    if result.returncode == 1:
        for line in result.stderr.splitlines():
            if line.startswith(VIOLATION_PREFIX):
                return "FAILED", line
    return "ERROR", result.stderr.strip() or f"Contract test exited with code {result.returncode}."


def assess(source):
    baseline, diagnostic = run_case(source)
    report = {"baseline": {"status": baseline, "diagnostic": diagnostic}, "mutations": []}
    if baseline != "PASSED":
        return report, 2

    outcomes = {"PASSED": "SURVIVED", "FAILED": "KILLED", "ERROR": "ERROR"}
    for name, replacement in MUTATIONS:
        result, diagnostic = run_case(source, replacement)
        report["mutations"].append({"mutation": name, "status": outcomes[result], "diagnostic": diagnostic})

    statuses = {mutation["status"] for mutation in report["mutations"]}
    if "ERROR" in statuses:
        return report, 2
    return report, int("SURVIVED" in statuses)


if __name__ == "__main__":
    report, status = assess(Path(__file__).resolve().parent)
    print(json.dumps(report, indent=2))
    raise SystemExit(status)
