"""Small integration checks for the disposable SQLite layout comparison."""
from contextlib import closing
from pathlib import Path
import shutil
import sqlite3
import subprocess
import tempfile
import unittest
from unittest.mock import patch

import benchmark_layouts as bench


class Layouts(unittest.TestCase):
    def setUp(self):
        self.vt = shutil.which("vt")
        self.assertIsNotNone(self.vt, "build vt and add it to PATH")
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)
        self.patch = patch.dict(bench.SCALES, {"tiny": (3, 5)})
        self.patch.start()
        self.addCleanup(self.patch.stop)

    def fixture(self, layout):
        root = self.root / layout
        root.mkdir()
        subprocess.run(["git", "init", "-q"], cwd=root, check=True)
        subprocess.run([self.vt, "init"], cwd=root, check=True, stdout=subprocess.DEVNULL)
        bench.write(root, layout, "tiny")
        bench.inspect(root, "tiny")
        bench.ordered_reads(root, "tiny")
        return root

    def test_equivalent_history(self):
        outputs = [bench.read(self.vt, self.fixture(layout), False)[0] for layout in bench.LAYOUTS]
        self.assertEqual(len(set(outputs)), 1)

    def test_damaged_outcome(self):
        root = self.fixture("clustered")
        with closing(sqlite3.connect(root / bench.DATABASE)) as db:
            db.execute("UPDATE verification_evidence SET duration_ms=999 WHERE id=2")
            db.commit()
            with self.assertRaisesRegex(ValueError, "nonempty"):
                bench.configure(db, "covering")
        with self.assertRaisesRegex(ValueError, "lost or changed outcomes"):
            bench.inspect(root, "tiny")

    def test_changed_fixture_fields(self):
        for layout, table, field, message in (
            ("clustered", "verification_evidence", "selector='other'", "outcomes"),
            ("short", "verification_evidence", "exit_code=NULL", "outcomes"),
            ("covering", "verification_evidence", "recorded_at='wrong'", "outcomes"),
            ("rowid", "manual_evidence", "recorded_at='wrong'", "reviews"),
        ):
            with self.subTest(field=field, table=table):
                root = self.fixture(layout)
                with closing(sqlite3.connect(root / bench.DATABASE)) as db:
                    db.execute(f"UPDATE {table} SET {field} WHERE id=2")
                    db.commit()
                with self.assertRaisesRegex(ValueError, message):
                    bench.inspect(root, "tiny")

    def test_changed_response(self):
        with patch.object(bench, "isolated", return_value={}), \
             patch.object(bench, "ordered_reads", return_value=1), \
             patch.object(bench, "inspect", return_value=[]), \
             patch.object(bench, "read", side_effect=[(b'{"entries":[0,1,2,3,4,5,6,7,8,9]}', 1),
                                                    (b'{"entries":[]}', 1)]):
            with self.assertRaisesRegex(ValueError, "history mismatch"):
                bench.measure(Path(self.vt), "tiny")


if __name__ == "__main__":
    unittest.main()
