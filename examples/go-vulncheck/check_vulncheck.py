"""Check govulncheck normalization and policy on deterministic fixture modules.

fixed/ calls golang.org/x/oauth2/jws.Verify at v0.27.0, where GO-2025-3488 is
fixed; violation/ calls it at v0.26.0 and uncalled/ only imports its package.
All three run the pinned scanner against the
committed advisory, so results do not depend on the public database.
"""
import copy
import json
import os
from pathlib import Path
import re
import tempfile
import unittest

from vulncheck import HERE, SCANNER_VERSION, build_database, normalize, scan


def stream(objects):
    return "\n".join(json.dumps(o) for o in objects)


class VulncheckTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.fixed = scan(HERE / "fixed")
        cls.violation = scan(HERE / "violation")
        cls.uncalled = scan(HERE / "uncalled")

    def test_fixed_module_passes(self):
        self.assertEqual(self.fixed["findings"], [])
        self.assertIn({"name": "golang.org/x/oauth2", "version": "v0.27.0"}, self.fixed["packages"])

    def test_violation_reports_called_symbol(self):
        expected = json.loads((HERE / "expected-violation.json").read_text())
        self.assertEqual(self.violation["findings"], expected)
        self.assertEqual(self.violation["not_called"], [])

    def test_missing_database_is_an_error(self):
        with self.assertRaisesRegex(RuntimeError, "govulncheck exited"):
            scan(HERE / "violation", advisories=None)

    def test_invalid_scanner_output(self):
        with tempfile.TemporaryDirectory() as temp:
            modified = build_database(HERE / "advisories", Path(temp) / "db")
        module = "example.com/go-vulncheck/violation"
        good = [{"config": {"scanner_name": "govulncheck", "scanner_version": SCANNER_VERSION,
                            "scan_level": "symbol", "scan_mode": "source", "db_last_modified": modified}},
                {"SBOM": {"roots": [module], "modules": [{"path": module},
                                                          {"path": "golang.org/x/oauth2", "version": "v0.26.0"}]}},
                {"osv": {"id": "GO-2025-3488"}},
                {"finding": {"osv": "GO-2025-3488", "fixed_version": "v0.27.0", "trace": [
                    {"module": "golang.org/x/oauth2", "version": "v0.26.0",
                     "package": "golang.org/x/oauth2/jws", "function": "Verify"},
                    {"module": module, "package": module, "function": "main"}]}}]
        self.assertEqual(len(normalize(0, stream(good), module, modified)["findings"]), 1)

        def variant(change):
            objects = copy.deepcopy(good)
            change(objects)
            return stream(objects)

        cases = {
            "scanner error": (3, stream(good), modified),
            "malformed JSON": (0, "{", modified),
            "no config": (0, variant(lambda o: o.pop(0)), modified),
            "other scanner version": (0, variant(lambda o: o[0]["config"].update(scanner_version="v1.10.0")), modified),
            "module scan level": (0, variant(lambda o: o[0]["config"].update(scan_level="module")), modified),
            "empty database": (0, variant(lambda o: o[0]["config"].update(db_last_modified="0001-01-01T00:00:00Z")), modified),
            "no database expected": (0, stream(good), None),
            "other module scanned": (0, variant(lambda o: o[1]["SBOM"].update(roots=["example.com/other"])), modified),
            "prefix of another module": (0, variant(lambda o: o[1]["SBOM"].update(roots=[module + "2"])), modified),
            "no packages scanned": (0, variant(lambda o: o[1]["SBOM"].update(roots=[])), modified),
            "unknown advisory": (0, variant(lambda o: o.pop(2)), modified),
            "empty trace": (0, variant(lambda o: o[3]["finding"].update(trace=[])), modified),
            "unscanned version": (0, variant(lambda o: o[3]["finding"]["trace"][0].update(version="v0.1.0")), modified),
        }
        for name, (code, output, db_modified) in cases.items():
            with self.subTest(name):
                with self.assertRaises((KeyError, ValueError, RuntimeError)):
                    normalize(code, output, module, db_modified)

    def test_uncalled_vulnerability_is_informational(self):
        report = self.uncalled
        self.assertEqual((report["findings"], report["not_called"]), ([], ["GO-2025-3488"]))

    def test_database_is_deterministic(self):
        contents = []
        for _ in range(2):
            with tempfile.TemporaryDirectory() as temp:
                build_database(HERE / "advisories", Path(temp) / "db")
                contents.append({p.relative_to(temp).as_posix(): p.read_bytes()
                                 for p in sorted(Path(temp).rglob("*.json"))})
        self.assertEqual(contents[0], contents[1])
        self.assertEqual(set(contents[0]), {"db/ID/GO-2025-3488.json", "db/index/db.json", "db/index/modules.json"})
        index = json.loads(contents[0]["db/index/modules.json"])
        self.assertEqual(index, [{"path": "golang.org/x/oauth2", "vulns": [
            {"id": "GO-2025-3488", "modified": "2026-11-23T21:12:28.594539883Z", "fixed": "0.27.0"}]}])

    def test_index_omits_ambiguous_fix(self):
        record = json.loads((HERE / "advisories/GO-2025-3488.json").read_text())
        record["affected"][0]["ranges"][0]["events"].append({"introduced": "0.30.0"})
        with tempfile.TemporaryDirectory() as temp:
            Path(temp, "in").mkdir()
            Path(temp, "in", "GO-2025-3488.json").write_text(json.dumps(record))
            build_database(Path(temp, "in"), Path(temp, "db"))
            index = json.loads(Path(temp, "db/index/modules.json").read_text())
        self.assertNotIn("fixed", index[0]["vulns"][0])

    def test_scanner_is_pinned(self):
        tools = (HERE / "tools/go.mod").read_text()
        self.assertRegex(tools, r"golang.org/x/vuln " + re.escape(SCANNER_VERSION) + r"\b")
        self.assertIn("tool golang.org/x/vuln/cmd/govulncheck", tools)


if __name__ == "__main__":
    os.chdir(Path(__file__).parent)
    unittest.main()
