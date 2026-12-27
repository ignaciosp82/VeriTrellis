"""Controlled fixtures for the advisory coverage summary."""

import io
import tempfile
import unittest
from contextlib import redirect_stdout
from pathlib import Path

from compare_coverage import report


class CoverageComparison(unittest.TestCase):
    def setUp(self):
        workspace = tempfile.TemporaryDirectory()
        self.addCleanup(workspace.cleanup)
        self.root = Path(workspace.name)
        for side in ("base", "head"):
            directory = self.root / ("coverage-" + side)
            directory.mkdir()
            (directory / "config.txt").write_text("go1.27.5\nlinux\namd64\n0\n")
            (directory / "coverage.out").write_text(
                "mode: set\np/a.go:1.1,2.1 3 0\np/a.go:1.1,2.1 3 1\np/a.go:3.1,4.1 1 0\n"
            )
        self.head = self.root / "coverage-head"

    def summary(self):
        output = io.StringIO()
        with redirect_stdout(output):
            report(self.root)
        return output.getvalue()

    def test_unchanged_counts_shared_blocks_once(self):
        text = self.summary()
        self.assertIn("| head | 3 | 4 | 75.00% |", text)
        self.assertIn("+0.00 percentage points", text)
        self.assertNotIn("decreased", text)

    def test_reduced_coverage(self):
        (self.head / "coverage.out").write_text(
            "mode: set\np/a.go:1.1,2.1 3 0\np/a.go:3.1,4.1 1 1\n"
        )
        text = self.summary()
        self.assertIn("-50.00 percentage points", text)
        self.assertIn("Covered statements -2, measured statements +0", text)
        self.assertIn("decreased", text)

    def test_scope_growth(self):
        with (self.head / "coverage.out").open("a") as profile:
            profile.write("p/new.go:1.1,2.1 4 0\n")
        text = self.summary()
        self.assertIn("Covered statements +0, measured statements +4", text)
        self.assertIn("only in head 1", text)

    def test_missing_empty_or_invalid(self):
        path = self.head / "coverage.out"
        path.unlink()
        self.assertIn("Comparison unavailable", self.summary())
        for data in ("mode: set\n", "broken", "mode: count\np/a.go:1.1,2.1 1 1\n",
                     "mode: set\np/a.go:1.1,2.1 3 1\np/a.go:1.1,2.1 1 0\n"):
            with self.subTest(data=data):
                path.write_text(data)
                self.assertIn("Comparison unavailable", self.summary())
                self.assertNotIn("percentage points", self.summary())

    def test_incompatible_settings(self):
        (self.head / "config.txt").write_text("go1.27.5\nlinux\namd64\n1\n")
        self.assertIn("settings differ", self.summary())
        self.assertNotIn("percentage points", self.summary())


if __name__ == "__main__":
    unittest.main()
