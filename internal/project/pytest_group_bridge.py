import contextlib
import json
import os
import sys

import pytest


class SelectedCases:
    def __init__(self, selectors):
        self.cases = {
            selector: {"matched": 0, "phases": {}, "duplicate": False, "failed": False, "expected_failure": False}
            for selector in selectors
        }

    # Collect the file and keep the exact nodes, so a missing one does not stop
    # the others. A node collected twice is ambiguous and never runs.
    @pytest.hookimpl(trylast=True)
    def pytest_collection_finish(self, session):
        for item in session.items:
            if item.nodeid in self.cases:
                self.cases[item.nodeid]["matched"] += 1
        session.items[:] = [
            item for item in session.items if self.cases.get(item.nodeid, {}).get("matched") == 1
        ]

    def pytest_runtest_logreport(self, report):
        case = self.cases.get(report.nodeid)
        if case is None:
            return
        if report.when in case["phases"]:
            case["duplicate"] = True
        # A retry repeats phases. Keep the first one that did not pass, because a
        # cleanup error that the retry hides still belongs to a shared fixture.
        if case["phases"].get(report.when, "passed") == "passed":
            case["phases"][report.when] = report.outcome
        case["failed"] |= report.failed
        case["expected_failure"] |= hasattr(report, "wasxfail")


selectors = sys.argv[1:]
report_path = os.environ.pop("VT_PYTEST_REPORT")
selected = SelectedCases(selectors)
args = ["--rootdir=.", "-p", "no:cacheprovider", "--", selectors[0].split("::", 1)[0]]
with contextlib.redirect_stdout(sys.stderr):
    exit_code = int(pytest.main(args, plugins=[selected]))
result = {"exit_code": exit_code, "cases": selected.cases}
if report_path == "-":
    json.dump(result, sys.stdout)
else:
    with open(report_path, "w", encoding="utf-8") as report:
        json.dump(result, report)
sys.exit(exit_code)
