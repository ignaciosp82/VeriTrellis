import json
from pathlib import Path
import shutil
import subprocess
import sys
from tempfile import TemporaryDirectory
import unittest

from mutation_pilot import assess


PILOT = Path(__file__).resolve().parent


class MutationPilotTest(unittest.TestCase):
    def test_distinguishes_detection_survival_and_execution_error(self):
        files = [PILOT / name for name in ("service.py", "openapi.json", "contract_check.py")]
        original = [path.read_bytes() for path in files]
        command = [sys.executable, "-B", str(PILOT / "mutation_pilot.py")]
        result = subprocess.run(command, capture_output=True, text=True, timeout=40)
        self.assertEqual(result.returncode, 2, result.stderr)
        report = json.loads(result.stdout)
        self.assertEqual(report["baseline"]["status"], "PASSED")
        mutations = {row["mutation"]: row for row in report["mutations"]}
        self.assertEqual({name: row["status"] for name, row in mutations.items()}, {
            "missing-version": "KILLED", "different-version": "SURVIVED", "handler-error": "ERROR",
        })
        self.assertIn("'version' is a required property", mutations["missing-version"]["diagnostic"])
        self.assertIn("mutation interrupted the handler", mutations["handler-error"]["diagnostic"])
        self.assertEqual([path.read_bytes() for path in files], original)

    def test_failing_baseline_stops_the_assessment(self):
        with TemporaryDirectory(prefix="vt-http-broken-baseline-") as temporary:
            directory = Path(temporary)
            shutil.copyfile(PILOT / "contract_check.py", directory / "contract_check.py")
            shutil.copyfile(PILOT / "openapi.json", directory / "openapi.json")
            source = (PILOT / "service.py").read_text(encoding="utf-8").replace(', "version": "1.0.0"', "", 1)
            (directory / "service.py").write_text(source, encoding="utf-8")
            report, status = assess(directory)
        self.assertEqual(status, 2)
        self.assertEqual(report["baseline"]["status"], "FAILED")
        self.assertEqual(report["mutations"], [])


if __name__ == "__main__":
    unittest.main()
