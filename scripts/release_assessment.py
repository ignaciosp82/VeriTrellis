"""Exercise release assessment against disposable Git projects and signed evidence."""
import json
import os
import subprocess
from pathlib import Path
import tempfile
import unittest

from acceptance import commit, fixture, prepare, report, run, verify


class ReleaseAssessment(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = root = Path(tmp.name).resolve() / "repo"
        root.mkdir()
        fixture(root, "links", False)
        self.spec = root / "openspec/specs/example/spec.md"
        self.original = self.spec.read_text().split("### Requirement: REQ-002")[0]
        self.spec.write_text(self.original)
        self.config = root / "veritrellis.toml"
        self.mapping = root / "mapping.yaml"

    def assess(self, code, *args):
        raw = run(self.root, "vt", "release", "verify", "--base", "HEAD^",
                  "--format", "json", *args, expected=code)
        decision = json.JSONDecoder().raw_decode(raw)[0]
        self.assertEqual(decision["decision"], ["APPROVED", "REJECTED", "INCOMPLETE"][code])
        return decision

    def test_scope(self):
        root = self.root
        prepare(root)
        verify(root, 0)
        extra = root / "openspec/specs/new/spec.md"
        extra.parent.mkdir()
        extra.write_text("## Requirements\n### Requirement: REQ-003 New\n#### Scenario: SC-003 Untested\n")
        candidate = commit(root, "openspec")
        verify(root, 0)
        db = root / ".veritrellis/state.db"
        before = db.read_bytes()
        stale = self.assess(2)
        self.assertIn("vt requirements import", str(stale["reasons"]))
        self.assertEqual(stale["scope"]["requirements"], 2)
        self.assertEqual(stale["gate"]["result"], "INDETERMINATE")
        self.assertEqual(before, db.read_bytes())
        run(root, "vt", "requirements", "import", "--apply")
        result = self.assess(2)
        self.assertEqual(result["target"]["commit"], candidate)
        self.assertEqual(result["missing_evidence"][0]["criterion"], "SC-003")
        extra.unlink()
        for content in [self.original, self.original + "\n#### Scenario: SC-004 Added\n",
                        self.original, self.original.replace("Execute", "Edited"),
                        self.original.replace("Execution", "Changed").replace("Execute", "Edited"),
                        "## Requirements\n"]:
            self.spec.write_text(content)
            commit(root, "openspec")
            self.assertIn("vt requirements import", str(self.assess(2)["reasons"]))
            run(root, "vt", "requirements", "import", "--apply")
        self.assertEqual(self.assess(2)["scope"]["requirements"], 0)

    def test_mixed_checks(self):
        root = self.root
        self.mapping.write_text(self.mapping.read_text().replace("[smoke]", "[smoke, second]", 1))
        with self.config.open("a") as out:
            out.write('\n[profiles.second]\nselector="second"\ncommand=["python","-B","check.py"]\ntimeout_seconds=15\n')
        prepare(root)
        verify(root, 0)
        verify(root, 0, profile="second")
        (root / "check.py").write_text("raise SystemExit(1)")
        commit(root, "check.py")
        verify(root, 1)
        policy = root.parent / "waiver.toml"
        policy.write_text('[quality_gates]\nmaximum_regressions=0\n[[exceptions]]\n'
                          'rule="maximum_regressions"\nowner="qa"\nreason="known"\nexpires=2999-01-01T00:00:00Z\n')
        for args in [(), ("--policy", str(policy))]:
            result = self.assess(1, *args)
            self.assertEqual(result["regressions"][0]["selector"], "smoke")
            missing, = result["missing_evidence"]
            self.assertEqual((missing["selector"], missing["reason"]), ("second", "NOT_RUN"))

    def test_manual_origin(self):
        root = self.root
        self.spec.write_text(self.original + "\n#### Scenario: SC-002 Review\n")
        self.mapping.write_text(self.mapping.read_text().split("  - id: REQ-002")[0] +
                                "      - id: SC-002\n        manual: true\n")
        key = root.parent / "ci.key"
        public = run(root, "vt", "evidence", "keygen", "--output", str(key)).splitlines()[-1]
        self.config.write_text('[project]\nid="example"\n[evidence.trust.keys]\n' + public + '\n' + self.config.read_text())
        prepare(root)
        verify(root, 0)
        (root / "note").touch()
        candidate = commit(root, "note")
        verify(root, 0)
        run(root, "vt", "evidence", "add-manual", "--requirement", "REQ-001", "--criterion",
            "SC-002", "--author", "Reviewer", "--result", "passed", "--description", "Reviewed")
        target = root.parent / "other"
        run(root, "git", "clone", "-q", str(root), str(target))
        run(target, "vt", "init")
        run(target, "vt", "requirements", "import", "--apply")
        for revision in ["HEAD^", "HEAD"]:
            bundle = root.parent / ("base.zip" if revision == "HEAD^" else "head.zip")
            subprocess.run(["vt", "evidence", "export", "--revision", revision, "--output", str(bundle)],
                           cwd=root, env=dict(os.environ, VT_EVIDENCE_SIGNING_KEY=key.read_text().strip()),
                           check=True, capture_output=True, timeout=90)
            run(target, "vt", "evidence", "import", str(bundle))
        self.root = target
        review = report(target)["requirements"][0]["criteria"][1]["manual_history"][0]
        manual, = [e for e in self.assess(0)["evidence"] if e["kind"] == "manual"]
        self.assertEqual(manual["revision"], candidate)
        for field in ("author", "anchor", "imported_from"):
            self.assertEqual(manual[field], review[field])
        self.assertIn("1 manual, 2 imported", run(target, "vt", "release", "verify", "--base", "HEAD^"))


if __name__ == "__main__":
    unittest.main()
