"""Check the policy independently of the expected negative vt runs in CI."""
import json
import os
from pathlib import Path
import unittest

from policy import violations
from scan import scan


class PolicyTests(unittest.TestCase):
    def test_compliant(self):
        report = scan("unaffected.json")
        self.assertEqual(report, json.loads(Path("compliant.json").read_text()))
        self.assertEqual(violations(report, "high"), [])

    def test_threshold(self):
        report = scan("advisories.json")
        self.assertEqual(violations(report, "high"), json.loads(Path("advisories.json").read_text()))
        self.assertEqual(violations(report, "critical"), [])

    def test_invalid(self):
        report = scan("advisories.json")
        report["findings"][0]["severity"] = "unknown"
        for invalid in [report, {}, json.loads(Path("incomplete.json").read_text())]:
            with self.assertRaises((KeyError, ValueError)):
                violations(invalid, "high")


if __name__ == "__main__":
    os.chdir(Path(__file__).parent)
    unittest.main()
