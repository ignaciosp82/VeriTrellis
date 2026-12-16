"""Exercise README publication against a disposable Git remote."""
import json
from pathlib import Path
import shutil
import tempfile
import unittest

from publish_badges import ACCOUNT, BADGES, EMAIL, RUNS, git, publish


class PublicationTest(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        base = Path(temp.name)
        root = self.root = base / "repo"
        self.remote = base / "remote.git"
        git(base, "init", "--bare", "-q", "--initial-branch=main", str(self.remote))
        git(base, "init", "-q", "--initial-branch=main", str(root))
        git(root, "remote", "add", "origin", str(self.remote))
        git(root, "config", "core.autocrlf", "false")
        shutil.copy2("README.md", root)
        shutil.copytree("docs/badges", root / "docs/badges")
        git(root, "add", ".")
        git(root, "-c", f"user.name={ACCOUNT}", "-c", f"user.email={EMAIL}",
            "-c", "commit.gpgsign=false", "commit", "-qm", "Fixture")
        git(root, "push", "-q", "origin", "main")
        self.sha = git(root, "rev-parse", "HEAD")
        artifact = self.artifact = base / "publication"
        badges = artifact / "badges"
        badges.mkdir(parents=True)
        for name in BADGES:
            (badges / f"{name}.svg").write_text(f'<svg aria-label="{name}: passing"/>')
            (badges / f"{name}.json").write_text(json.dumps({"label": name, "message": "passing"}))
        (artifact / "self-verification-revisions.json").write_text(json.dumps({
            "head": {"source": self.sha, "snapshot": "verified"}}))
        (artifact / "self-verification.json").write_text('{"revision":"verified"}')
        (artifact / "self-verification.html").write_text("<html></html>")

    def test_complete(self):
        publish(self.root, self.artifact, self.sha, "12345")
        log = git(self.remote, "log", "-1", "--format=%an %cn %s")
        self.assertIn(f"{ACCOUNT} {ACCOUNT}", log)
        self.assertIn("[skip ci]", log)
        self.assertIn(RUNS + "12345", git(self.remote, "show", "main:README.md"))
        for name in BADGES:
            self.assertEqual(git(self.remote, "show", f"main:docs/badges/{name}.svg"),
                             (self.artifact / "badges" / f"{name}.svg").read_text())
        published = git(self.remote, "rev-parse", "main")
        git(self.root, "switch", "--detach", self.sha)
        publish(self.root, self.artifact, self.sha, "12344")
        self.assertEqual(git(self.remote, "rev-parse", "main"), published)

    def test_incomplete(self):
        report = self.artifact / "self-verification.json"
        report.write_text('{"revision":"other"}')
        with self.assertRaises(ValueError):
            publish(self.root, self.artifact, self.sha, "12345")
        report.write_text('{"revision":"verified"}')
        (self.artifact / "badges/gate.svg").unlink()
        with self.assertRaises(FileNotFoundError):
            publish(self.root, self.artifact, self.sha, "12345")
        self.assertEqual(git(self.remote, "rev-parse", "main"), self.sha)
        self.assertEqual(git(self.root, "status", "--porcelain"), "")


if __name__ == "__main__":
    unittest.main()
