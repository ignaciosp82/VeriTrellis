import subprocess
import sys
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

import compare_benchmarks as bench
from benchmark_grouping import check_sample


class Comparison(unittest.TestCase):
    def test_noise_and_regression(self):
        for series, status in [([1, 1, 1], "stable"), ([1.2] * 3, "regression"),
                               ([1, 1.2, 1.3], "stable"), (None, "inconclusive"),
                               ([1, 1], "inconclusive"), ([1, float("nan"), 1], "inconclusive")]:
            with self.subTest(series=series):
                self.assertEqual(bench.classify([1] * 3, series)["status"], status)

    def test_incompatible_or_missing(self):
        base = {"context": {"scale": "15k"}, "samples": {}}
        for other in (None, base, dict(base, samples=None), dict(base, context={"scale": "1M"})):
            self.assertEqual(bench.compare(base, other)["status"], "inconclusive")

    def test_measured_error_is_fatal(self):
        project = unittest.mock.Mock()
        project.results.return_value = {"login": ["ERROR"]}
        with self.assertRaisesRegex(RuntimeError, "outcomes"):
            check_sample(project, {"checks": 1, "commands": 1}, {"login": ["PASSED"]}, 1)

    def test_complete_comparison(self):
        samples = {key: [1] * 3 for key in ("standalone_cold_s", "standalone_warm_s",
                   "grouped_cold_s", "grouped_warm_s", "cold_ms", "warm_ms", "upgrade_ms")}
        run = {"context": {"scale": "15k"}, "samples": samples}
        self.assertEqual(bench.compare(run, run)["status"], "stable")
        head = dict(run, samples=dict(samples, cold_ms=[2] * 3))
        self.assertEqual(bench.compare(run, head)["status"], "regression")
        self.assertEqual(bench.compare(run, dict(head, context={"scale": "1M"}))["status"], "inconclusive")

    def test_failed_checks_leave_no_report(self):
        with tempfile.TemporaryDirectory() as tmp:
            out = Path(tmp) / "report.json"
            with patch.object(sys, "argv", ["compare", "seed", "base", "head", str(out)]), \
                 patch.object(subprocess, "run", side_effect=subprocess.CalledProcessError(1, "fixture")):
                with self.assertRaises(subprocess.CalledProcessError):
                    bench.main()
            self.assertFalse(out.exists())


if __name__ == "__main__":
    unittest.main()
