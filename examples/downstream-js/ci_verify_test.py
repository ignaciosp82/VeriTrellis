import unittest

from ci_verify import all_current_checks_pass, summarize


class VerificationSummaryTest(unittest.TestCase):
    def test_renders_confirmed_transitions_from_vt(self):
        for state, base, head in [("REGRESSION", "PASSED", "FAILED"), ("FIXED", "FAILED", "PASSED")]:
            with self.subTest(state=state):
                change = {"criterion": "DIS-001-01", "kind": "automated", "selector": "negative-discount",
                          "profile": "negative-discount", "state": state,
                          "base_evidence": {"result": base, "id": 1}, "head_evidence": {"result": head, "id": 2}}
                report = {
                    "summary": {"current_test_outcomes": {head: 1}},
                    "comparison": {"potentially_affected": ["DIS-001"]},
                    "evolution": {"base": "base", "head": "merge", "counts": {state: 1},
                                  "requirements": [{"id": "DIS-001", "changes": [change]}]},
                }
                output = summarize(report, {"excluded": [{}]}, True, "https://github.com/actions/artifacts/123")
                self.assertIn(f"{state} | {base} #1 | {head} #2", output)
                self.assertIn("Potentially affected: DIS-001", output)
                self.assertIn("- Excluded checks: 1", output)
                self.assertIn("[Download the full HTML and JSON reports](<https://github.com/actions/artifacts/123>)", output)

    def test_discloses_gaps_and_unavailable_reports(self):
        change = {"criterion": "SC|001", "kind": "manual", "state": "MISSING_EVIDENCE", "reason": "<no review>"}
        report = {"summary": {"current_test_outcomes": {}},
                  "evolution": {"base": "base", "head": "merge", "counts": {"MISSING_EVIDENCE": 1},
                                "requirements": [{"id": "REQ-001", "changes": [change]}]}}
        output = summarize(report, {}, True, "")
        self.assertIn("SC&#124;001 | manual | MISSING&#95;EVIDENCE | — | — | &lt;no review&gt;", output)
        self.assertNotIn("REGRESSION", output)
        self.assertNotIn("FIXED", output)
        self.assertIn("No verification report was produced.", summarize({}, {}, True, ""))
        report.pop("evolution")
        report["comparison_issue"] = "Base revision unavailable"
        self.assertIn("Base revision unavailable", summarize(report, {}, True, ""))
        self.assertNotIn("Verification evolution", summarize(report, {}, False, ""))

    def test_gate_requires_passing_evidence_for_the_proposed_plan(self):
        plan = {"checks": [{"requirement": "R", "criterion": "C", "profile": "P", "selector": "S"}]}
        check = {"selector": "S", "evidence": []}
        report = {"requirements": [{"id": "R", "criteria": [{"id": "C", "checks": [check]}]}]}
        self.assertFalse(all_current_checks_pass(plan, report))
        check["evidence"] = [{"profile": "P", "result": "FAILED"}]
        self.assertFalse(all_current_checks_pass(plan, report))
        check["evidence"] = [{"profile": "P", "result": "PASSED"}]
        self.assertTrue(all_current_checks_pass(plan, report))
        self.assertFalse(all_current_checks_pass({}, report))


if __name__ == "__main__":
    unittest.main()
