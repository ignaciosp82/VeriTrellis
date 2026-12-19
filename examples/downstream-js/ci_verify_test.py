import unittest

from ci_verify import comparison_base, gate_decision, summarize


class VerificationSummaryTest(unittest.TestCase):
    def test_selects_base_for_each_ci_mode(self):
        sha = "a" * 40
        for event, expected in [("detached", sha), ("merged_result", "HEAD^1"), ("merge_train", "HEAD^1")]:
            env = {"CI_PIPELINE_SOURCE": "merge_request_event", "CI_MERGE_REQUEST_EVENT_TYPE": event,
                   "CI_MERGE_REQUEST_DIFF_BASE_SHA": sha}
            self.assertEqual(comparison_base(env), expected)
        self.assertEqual(comparison_base({"CI_PIPELINE_SOURCE": "push"}), "HEAD^1")
        self.assertEqual(comparison_base({"GITHUB_EVENT_NAME": "push"}), "HEAD^1")
        self.assertEqual(comparison_base({"GITHUB_EVENT_NAME": "pull_request"}), "HEAD^1")
        with self.assertRaises(ValueError):
            comparison_base({"CI_PIPELINE_SOURCE": "merge_request_event", "CI_MERGE_REQUEST_DIFF_BASE_SHA": "--help"})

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
                self.assertIn("[Download the full HTML and JSON reports, gate decision and badges](<https://github.com/actions/artifacts/123>)", output)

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

    def test_gate_decision_requires_exit_code_json_and_badge_to_agree(self):
        for code, result in enumerate(("PASSED", "FAILED", "INDETERMINATE")):
            self.assertEqual(gate_decision(code, {"result": result}, {"message": result.lower()}), result)
        self.assertEqual(gate_decision(0, {"result": "PASSED"}, {"message": "failed"}), "")
        self.assertEqual(gate_decision(1, {"result": "PASSED"}, {"message": "passed"}), "")
        self.assertEqual(gate_decision(3, {}, {}), "")
        self.assertEqual(gate_decision(0, {}, {}), "")

    def test_summarizes_gate_rules(self):
        decision = {"result": "INDETERMINATE", "rules": [
            {"name": "minimum_verified_percentage", "threshold": 100, "observed": 100.0, "result": "PASSED"},
            {"name": "maximum_regressions", "threshold": 0, "observed": None, "result": "INDETERMINATE",
             "reason": "no comparable checks"}]}
        output = summarize({}, {}, False, "", decision)
        self.assertIn("Decision: **INDETERMINATE**", output)
        self.assertIn("| minimum&#95;verified&#95;percentage | 100 | 100 | PASSED |  |", output)
        self.assertIn("| maximum&#95;regressions | 0 | — | INDETERMINATE | no comparable checks |", output)
        self.assertIn("No quality gate decision was produced.", summarize({}, {}, False, ""))


if __name__ == "__main__":
    unittest.main()
