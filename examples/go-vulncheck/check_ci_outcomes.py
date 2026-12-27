"""Exercise the existing scanner on Linux without a live advisory service."""

import json
import unittest

from vulncheck import HERE, SCANNER_VERSION, scan


class DependencyOutcomes(unittest.TestCase):
    def test_clean(self):
        result = scan(HERE / "fixed")
        self.assertEqual(result["findings"], [])
        self.assertIn({"name": "golang.org/x/oauth2", "version": "v0.27.0"}, result["packages"])
        print("CLEAN fixed module", flush=True)

    def test_finding(self):
        result = scan(HERE / "violation")
        expected = json.loads((HERE / "expected-violation.json").read_text())
        self.assertEqual([item["advisory"] for item in result["findings"]], ["GO-2025-3488"])
        self.assertEqual(result["findings"], expected)
        print("FINDING GO-2025-3488 called by violation module", flush=True)

    def test_unavailable(self):
        # A compiler failure or missing scanner must not satisfy this case.
        with self.assertRaisesRegex(RuntimeError, r"creating client: stat .+/db: no such file or directory"):
            scan(HERE / "violation", advisories=None)
        print("ERROR unavailable advisory database (expected fixture)", flush=True)


if __name__ == "__main__":
    print(f"Testing govulncheck {SCANNER_VERSION}", flush=True)
    unittest.main()
