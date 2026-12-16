"""Exercise reversible removals against the same SQLite database across commits."""
import json
from pathlib import Path
import tempfile

from acceptance import commit, fixture, prepare, report, run, verify


def exercise(root):
    fixture(root, "links", False)
    spec = root / "openspec/specs/example/spec.md"
    original = spec.read_text()
    mapping = root / "mapping.yaml"
    old_links = mapping.read_text().replace("REQ-002\n    tests:", "REQ-002\n    criteria:\n      - id: SC-002\n        tests:")
    mapping.write_text(old_links)
    base = prepare(root)
    verify(root, 0)
    verify(root, 0, "REQ-002", "SC-002")
    spec.write_text("## Requirements\n\n" + original[original.index("### Requirement: REQ-002"):].replace("SC-002", "SC-003"))
    mapping.write_text(old_links.replace("SC-002", "SC-003"))
    head = commit(root, "openspec", "mapping.yaml")
    command = ("vt", "requirements", "import")
    preview = run(root, *command)
    assert "retire REQ-001" in preview and "retire-criteria REQ-002" in preview, preview
    assert run(root, *command) == preview
    run(root, *command, "--apply")
    assert "retire" not in run(root, *command, "--apply")
    data = report(root, "--base", base)
    remaining, = data["requirements"]
    assert remaining["id"] == "REQ-002" and len(remaining["criteria"]) == 1
    assert data["summary"]["confirmed_regressions"] == 0
    assert data["comparison"]["removed"] == [
        {"requirement": "REQ-001"},
        {"requirement": "REQ-001", "criterion": "SC-001"},
        {"requirement": "REQ-002", "criterion": "SC-002"},
    ]
    for args in [("diff",), ("report", "--format", "markdown"), ("report", "--format", "html")]:
        output = run(root, "vt", *args, "--base", base)
        assert "Removed requirement: REQ-001" in output and "SC-002" in output
    for req in ("REQ-001", "REQ-002"):
        entry, = json.loads(run(root, "vt", "history", "--format", "json", req))["entries"]
        assert entry["revision"] == base and entry["result"] == "PASSED"
    spec.write_text(original)
    mapping.write_text(old_links)
    commit(root, "openspec", "mapping.yaml")
    run(root, *command, "--apply")
    restored = report(root, "--base", base)
    assert not restored["comparison"].get("removed")
    assert len(restored["requirements"]) == 2
    for req in restored["requirements"]:
        criterion, = req["criteria"]
        assert criterion["evidence_history"][0]["revision"] == base
    assert "SC-003" in run(root, "vt", "diff", "--base", head)


if __name__ == "__main__":
    with tempfile.TemporaryDirectory() as tmp:
        exercise(Path(tmp).resolve())
