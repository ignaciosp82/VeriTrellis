"""Check normalization and policy on recorded OSV-Scanner 2.8.0 output.

Runs without the scanner, independently of the expected negative vt runs in CI.
"""
import copy
import hashlib
import json
import os
from pathlib import Path
import tempfile
import unittest

from policy import CASES, violations
from scan import build_database, normalize


def recorded(case):
    return Path(f"fixtures/osv-{case}.json").read_text()


class PolicyTests(unittest.TestCase):
    def test_compliant(self):
        report = normalize(0, recorded("compliant"), "compliant/package-lock.json")
        self.assertEqual(report, json.loads(Path("compliant.json").read_text()))
        self.assertEqual(violations(report, "high"), [])

    def test_threshold(self):
        report = normalize(1, recorded("violation"), "violation/package-lock.json")
        expected = json.loads(Path("expected-violation.json").read_text())
        self.assertEqual(violations(report, "high"), expected)
        self.assertEqual(violations(report, "critical"), [])

    def test_invalid_scanner_output(self):
        raw = json.loads(recorded("violation"))
        no_severity = copy.deepcopy(raw)
        del no_severity["results"][0]["packages"][0]["vulnerabilities"][0]["database_specific"]["severity"]
        no_package = copy.deepcopy(raw)
        no_package["results"][0]["packages"] = []
        cases = [
            (127, recorded("violation"), "violation/package-lock.json"),  # scanner error
            (1, "{", "violation/package-lock.json"),  # malformed JSON
            (1, "{}", "violation/package-lock.json"),  # missing results
            (0, recorded("violation"), "violation/package-lock.json"),  # exit code without findings
            (1, recorded("compliant"), "compliant/package-lock.json"),  # findings without exit code
            (1, recorded("violation"), "other/package-lock.json"),  # lockfile not scanned
            (1, json.dumps(no_severity), "violation/package-lock.json"),
            (0, json.dumps(no_package), "violation/package-lock.json"),
        ]
        for code, output, lockfile in cases:
            with self.subTest(code=code, output=output[:20], lockfile=lockfile):
                with self.assertRaises((KeyError, ValueError, RuntimeError)):
                    normalize(code, output, lockfile)

    def test_invalid_report(self):
        report = normalize(1, recorded("violation"), "violation/package-lock.json")
        unknown = copy.deepcopy(report)
        unknown["findings"][0]["severity"] = "unknown"
        stranger = copy.deepcopy(report)
        stranger["findings"][0]["version"] = "1.0.0"
        for invalid in [unknown, stranger, {}, {"complete": False, "findings": []}]:
            with self.assertRaises((KeyError, ValueError)):
                violations(invalid, "high")

    def test_database_is_deterministic(self):
        digests = []
        for _ in range(2):
            with tempfile.TemporaryDirectory() as cache:
                build_database(Path("advisories"), cache)
                digests.append(hashlib.sha256(Path(cache, "osv-scalibr/npm/all.zip").read_bytes()).hexdigest())
        self.assertEqual(digests[0], digests[1])

    def test_timeout_case_exceeds_profile(self):
        profile = Path("veritrellis.toml").read_text().split("[profiles.timeout]")[1]
        self.assertIn("timeout_seconds = 3", profile)
        self.assertGreater(CASES["timeout"][2], 3)


if __name__ == "__main__":
    os.chdir(Path(__file__).parent)
    unittest.main()
