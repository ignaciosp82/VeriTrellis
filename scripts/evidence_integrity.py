"""Replay signed historical and portable evidence with two independent checkouts."""
from contextlib import closing
import json
import os
from pathlib import Path
import shutil
import sqlite3
import tempfile
from zipfile import ZipFile

from acceptance import commit, fixture, prepare, report, run, verify


def exercise(tmp):
    source, target = tmp / "source", tmp / "target"
    fixture(source, "links", False)
    key = tmp / "signing.key"
    public = run(source, "vt", "evidence", "keygen", "--output", str(key)).splitlines()[-1]
    os.environ["VT_EVIDENCE_SIGNING_KEY"] = key.read_text().strip()
    config = source / "veritrellis.toml"
    config.write_text(f"""[project]
id = "integrity"
[evidence.trust]
match = "portable"
[evidence.trust.keys]
{public}
""" + config.read_text() + """
[profiles.scan]
selector = "package-lock.json"
command = ["python", "-B", "scan.py"]
result_format = "osv-scanner"
timeout_seconds = 15
""")
    (source / "package-lock.json").write_text("{}")
    scan = {"source": {"type": "lockfile", "path": "package-lock.json"},
            "packages": [{"package": {"name": "example", "version": "1"}}]}
    (source / "scan.py").write_text("print(" + repr(json.dumps({"results": [scan]})) + ")")
    links = source / "mapping.yaml"
    mappings = links.read_text().replace("[smoke]", "[package-lock.json]", 1).replace(
        "REQ-002\n    tests:", "REQ-002\n    criteria:\n      - id: SC-002\n        tests:")
    links.write_text(mappings)
    spec = source / "openspec/specs/example/spec.md"
    original = spec.read_text()
    base = prepare(source)
    verify(source, 0, profile="scan")
    for result in (0, 0, 1, 1, 1):
        if result:
            (tmp / "fail").touch()
        verify(source, result, "REQ-002", "SC-002")

    before = tmp / "before.zip"
    run(source, "vt", "evidence", "export", "--output", str(before))
    # Simulate attempts recorded before context hashes, then use the real signer.
    with closing(sqlite3.connect(source / ".veritrellis/state.db")) as db:
        with db:
            db.execute("UPDATE verification_evidence SET context_strict='', context_portable='' "
                       "WHERE profile='smoke'")
    apply = ("vt", "requirements", "import", "--apply")
    spec.write_text("## Requirements\n")
    links.write_text("requirements: []\n")
    commit(source, "openspec", "mapping.yaml")
    run(source, *apply)
    bundle = tmp / "history.zip"
    run(source, "vt", "evidence", "export", "--revision", base, "--output", str(bundle))
    with ZipFile(before) as first, ZipFile(bundle) as second:
        old = json.loads(first.read("evidence.json"))["automated"]
        new = json.loads(second.read("evidence.json"))["automated"]
        assert len(old) == len(new) == 6
        for row in old:
            if row["profile"] == "smoke":
                row["context_strict"] = row["context_portable"] = ""
        assert {r["uid"]: r for r in old} == {r["uid"]: r for r in new}
    spec.write_text(original)
    links.write_text(mappings)
    commit(source, "openspec", "mapping.yaml")
    run(source, *apply)
    trend = json.loads(run(source, "vt", "history", "--trend", "--format", "json"))
    initial, empty, restored = trend["revisions"]
    assert initial["total"] == restored["total"] == 2
    assert empty["scope"] == "snapshot" and empty["total"] == 0 and not empty["gap"], empty
    assert empty["removed"] == restored["added"] == [{"requirement": "REQ-001"}, {"requirement": "REQ-002"}]

    run(source, "git", "clone", "-q", str(source), str(target))
    run(target, "git", "checkout", "-q", base)
    run(target, "vt", "init")
    run(target, *apply)
    run(target, "vt", "evidence", "import", str(bundle))
    entries = json.loads(run(target, "vt", "history", "--format", "json", "REQ-002"))["entries"]
    assert sorted(e["result"] for e in entries) == ["FAILED"] * 3 + ["PASSED"] * 2
    quality = json.loads(run(target, "vt", "history", "--flaky", "--format", "json"))
    assert quality["minimum_attempts"] == 5 and not quality["counts"].get("FLAKY"), quality
    assert report(target)["requirements"][0]["state"] == "VERIFIED"
    # Keep git available but hide the scanner executable from the consumer.
    vt = shutil.which("vt")
    git = Path(shutil.which("git"))
    if os.name == "nt":
        os.environ["PATH"] = os.pathsep.join([str(git.parent), os.path.join(os.environ["SystemRoot"], "System32")])
    else:
        (tmp / "git").symlink_to(git)
        os.environ["PATH"] = str(tmp)
    assert not shutil.which("python")
    data = json.loads(run(target, vt, "report", "--format", "json"))
    assert data["requirements"][0]["state"] == "VERIFIED", data["requirements"][0]


if __name__ == "__main__":
    with tempfile.TemporaryDirectory() as directory:
        exercise(Path(directory).resolve())
