"""The profiler must charge nested costs once and reject partial traces."""
import unittest

from profile_snapshot import partition, stage


class SnapshotProfile(unittest.TestCase):
    def test_partition(self):
        samples = partition("""Type: cpu
----+-----
  20ms modernc.org/sqlite.(*conn).step
       database/sql.(*Rows).Next
       project.readSnapshot
----+-----
  10ms modernc.org/sqlite.(*conn).step
       project.validateCompactLinks
       project.readSnapshot
----+-----
  30ms runtime.gcBgMarkWorker
----+-----
""")
        self.assertEqual(samples, {"records SQLite step": 20,
                                   "links SQLite step": 10, "outside snapshot": 30})

    def test_scan_and_restore(self):
        self.assertEqual(stage("database/sql.(*Rows).Scan\nproject.validateCompactLinks\n"
                               "project.readSnapshot"), "links column transfer")
        self.assertEqual(stage("project.(*compactRead).restore\nproject.readSnapshot\n"
                               "database/sql.(*Conn).Raw"), "model reconstruction")

    def test_reject_incomplete_or_wrong_units(self):
        for trace in ("", "---+---\n 1s project.readSnapshot"):
            with self.assertRaises(ValueError):
                partition(trace)


if __name__ == "__main__":
    unittest.main()
