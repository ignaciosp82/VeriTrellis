import contextlib
import json
import os
import sys

import pytest


class SelectedCase:
    def __init__(self, selector):
        self.selector = selector
        self.collected = 0
        self.matched = 0
        self.phases = {}
        self.duplicate = False
        self.expected_failure = False

    @pytest.hookimpl(trylast=True)
    def pytest_collection_finish(self, session):
        self.collected = len(session.items)
        self.matched = sum(item.nodeid == self.selector for item in session.items)
        if self.collected != 1 or self.matched != 1:
            session.items.clear()

    def pytest_runtest_logreport(self, report):
        if report.nodeid != self.selector:
            return
        if report.when in self.phases:
            self.duplicate = True
        self.phases[report.when] = report.outcome
        self.expected_failure |= hasattr(report, "wasxfail")


selector = sys.argv[1]
report_path = os.environ.pop("VT_PYTEST_REPORT")
case = SelectedCase(selector)
args = ["--rootdir=.", "-p", "no:cacheprovider", "--", selector]
with contextlib.redirect_stdout(sys.stderr):
    exit_code = int(pytest.main(args, plugins=[case]))
result = {
    "selector": selector,
    "collected": case.collected,
    "matched": case.matched,
    "phases": case.phases,
    "duplicate": case.duplicate,
    "expected_failure": case.expected_failure,
    "exit_code": exit_code,
}
if report_path == "-":
    json.dump(result, sys.stdout)
else:
    with open(report_path, "w", encoding="utf-8") as report:
        json.dump(result, report)
sys.exit(exit_code)
