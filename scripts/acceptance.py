"""Replay acceptance scenarios using the vt binary from self_verify."""
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

import self_verify


SOURCE = Path(__file__).resolve().parents[1]


def run(root, *args, expected=0):
    p = subprocess.run(args, cwd=root, text=True, capture_output=True, timeout=90)
    if p.returncode != expected:
        raise RuntimeError(f"{args}: {p.returncode} {p.stdout}{p.stderr}")
    return (p.stdout + p.stderr).strip()


def commit(root, *paths):
    run(root, "git", "add", "-f", *paths)
    run(root, "git", "-c", "user.name=ignaciosp82", "-c",
        "user.email=5981108+ignaciosp82@users.noreply.github.com",
        "-c", "commit.gpgsign=false", "commit", "-qm", "Acceptance fixture")
    return run(root, "git", "rev-parse", "HEAD")


def prepare(root):
    run(root, "git", "init", "-q")
    run(root, "git", "config", "core.autocrlf", "false")
    base = commit(root, ".")
    run(root, "vt", "init")
    run(root, "vt", "scan")
    run(root, "vt", "requirements", "import", "--apply")
    return base


def verify(root, expected, req="REQ-001", criterion="SC-001", profile="smoke"):
    args = ("vt", "verify", "--requirement", req, "--criterion", criterion, "--profile", profile)
    plan = json.loads(run(root, *args, "--dry-run", "--format", "json"))
    run(root, *args, "--approve", plan["approval"], expected=expected)
    return plan["approval"]


def report(root, *args):
    return json.loads(run(root, "vt", "report", "--format", "json", *args))


def fixture(root, mode, reverse):
    spec = root / "openspec/specs/example/spec.md"
    spec.parent.mkdir(parents=True)
    spec.write_text("""## Requirements

### Requirement: REQ-001 Execution

The system SHALL treat this line as data.

echo injected > ../injected.txt

#### Scenario: SC-001 Execute

- **WHEN** checked
- **THEN** return the configured result

### Requirement: REQ-002 Trace

The system SHALL retain links.

#### Scenario: SC-002 Pending

- **WHEN** checked
- **THEN** remain pending
""")
    tests = "smoke"
    if mode == "precedence":
        tests = "blocked, smoke" if reverse else "smoke, blocked"
    (root / "mapping.yaml").write_text(f"""requirements:
  - id: REQ-001
    criteria:
      - id: SC-001
        tests: [{tests}]
  - id: REQ-002
    tests: [smoke]
""")
    (root / "veritrellis.toml").write_text(f"""[paths]
mappings = ["mapping.yaml"]
[security]
execution_mode = "local"
allow_network = true
[profiles.smoke]
selector = "smoke"
command = ["python", "-B", "check.py"]
timeout_seconds = {1 if mode == "timeout" else 15}
[profiles.blocked]
selector = "blocked"
command = ["vt-missing-program-xyz"]
timeout_seconds = 10
""")
    (root / "check.py").write_text(f"""from pathlib import Path
import time
time.sleep({10 if mode == "timeout" else 0})
raise SystemExit(int(Path("../fail").exists()))
""")


def exercise(root, mode, reverse=False):
    fixture(root, mode, reverse)
    base = prepare(root)
    if mode == "timeout":
        verify(root, 1)
        history = report(root)["requirements"][0]["criteria"][0]["evidence_history"]
        assert [e["result"] for e in history] == ["TIMEOUT"], history
        return
    if mode == "precedence":
        (root / "note").touch()
        commit(root, "note")
    else:
        approval = verify(root, 0)
        first, second = report(root)["requirements"]
        assert first["state"] == "VERIFIED", first
        assert second["criteria"][0]["state"] == "PENDING", second
        assert "Requirement test link: smoke" in run(root, "vt", "requirement", "REQ-002")
        assert not (root.parent / "injected.txt").exists()
        if mode == "links":
            return
    (root.parent / "fail").touch()
    failed = verify(root, 1)
    status = json.loads(run(root, "vt", "status", "--format", "json"))
    assert status["requirements"][0]["state"] == "FAILED", status
    if mode == "latest":
        assert approval == failed
    else:
        checks = report(root, "--base", base)["comparison"]["checks"]
        states = {c["selector"]: c["state"] for c in checks}
        assert states == {"smoke": "NEW_FAILURE", "blocked": "BLOCKED"}, checks


def contract(root):
    shutil.copytree(SOURCE / "examples/http-contract", root, ignore=shutil.ignore_patterns("__pycache__"))
    base = prepare(root)
    args = ("HTTP-001", "HTTP-001-01", "http-contract")
    verify(root, 0, *args)
    service = root / "service.py"
    service.write_text(service.read_text().replace(', "version": "1.0.0"', ''))
    head = commit(root, "service.py")
    diagnostic = run(root, sys.executable, "-B", "contract_check.py", expected=1)
    assert "'version' is a required property" in diagnostic, diagnostic
    verify(root, 1, *args)
    data = report(root, "--base", base)
    provenance = root.parent / "revisions.json"
    self_verify.check_comparison(data, base, head, base, head, provenance)
    assert json.loads(provenance.read_text()) == {
        "base": {"source": base, "snapshot": base}, "head": {"source": head, "snapshot": head}}
    check = next(c for c in data["comparison"]["checks"] if c["criterion"] == args[1])
    assert check["state"] == "REGRESSION", check
    history = data["requirements"][0]["criteria"][0]["evidence_history"]
    results = {e["id"]: (e["revision"], e["result"]) for e in history}
    assert results[check["base_evidence"]] == (base, "PASSED")
    assert results[check["head_evidence"]] == (head, "FAILED")


def offline(root):
    self_verify.docker_configuration()
    root.mkdir()
    fixture(root, "offline", False)
    # The read-only bind mount retains host permissions. UID 65532 needs
    # access only to these disposable inputs inside the private temp parent.
    binary = root / "vt"
    shutil.copyfile(shutil.which("vt"), binary)
    binary.chmod(0o755)
    spec = root / "openspec/specs/example/spec.md"
    for directory in (root, root / "openspec", root / "openspec/specs", spec.parent):
        directory.chmod(0o755)
    for source in (spec, root / "mapping.yaml", root / "veritrellis.toml"):
        source.chmod(0o644)
    output = run(root, "docker", "run", "--rm", "--network", "none", "--pull=never",
                 "--user", "65532:65532", "--read-only", "--tmpfs", "/work:rw,nosuid,nodev,mode=1777",
                 "-v", f"{root}:/source:ro", "-w", "/work", self_verify.DOCKER_IMAGE,
                 "sh", "-ec", """if command -v openspec; then exit 1; fi
cp -R /source/openspec /source/veritrellis.toml /source/mapping.yaml .
/source/vt init
/source/vt scan > scan.txt
grep REQ-001 scan.txt
/source/vt requirements import --apply
/source/vt requirement REQ-001""")
    assert "SC-001" in output, output


def missing_comparison(root):
    shutil.copytree(SOURCE / "examples/downstream-js", root)
    prepare(root)
    output = root.parent / "reports"
    output.mkdir()
    args = (sys.executable, "-B", "ci_verify.py")
    os.environ["GITHUB_EVENT_NAME"] = "push"
    # A first commit has no parent, so the regression rule has no base and the gate fails the job.
    run(root, *args, "verify", "--directory", output, expected=1)
    files = ("vt-plan.json", "vt-report.json", "vt-report.html", "vt-gate.json")
    artifacts = {name: (output / name).read_bytes() for name in files}
    assert all(artifacts.values())
    assert not json.loads(artifacts["vt-report.json"]).get("comparison")
    decision = json.loads(artifacts["vt-gate.json"])
    assert decision["result"] == "INDETERMINATE", decision
    assert json.loads((output / "vt-badges/gate.json").read_text(encoding="utf-8"))["message"] == "indeterminate"
    os.environ["GITHUB_EVENT_NAME"] = "pull_request"
    os.environ["GITHUB_STEP_SUMMARY"] = str(output / "summary.md")
    run(root, *args, "summary", "--directory", output)
    summary = (output / "summary.md").read_text(encoding="utf-8")
    assert "cannot resolve base revision" in summary or "Evolution is unavailable" in summary, summary
    assert all(label not in summary.upper() for label in ("REGRESSION:", "RECOVERY", "FIXED"))
    assert "Decision: **INDETERMINATE**" in summary and "requires --base" in summary, summary
    for name in files:
        assert (output / name).read_bytes() == artifacts[name]
    retained = SOURCE.parent / "missing-comparison"
    if retained.is_dir():
        for path in output.iterdir():
            if path.is_dir():
                shutil.copytree(path, retained / path.name, dirs_exist_ok=True)
            else:
                shutil.copy2(path, retained)


if __name__ == "__main__":
    if not __debug__:
        raise RuntimeError("Acceptance checks require Python assertions")
    mode = sys.argv[1]
    with tempfile.TemporaryDirectory() as tmp:
        root = Path(tmp) / "project"
        if mode == "contract":
            contract(root)
        elif mode == "offline":
            offline(root)
        elif mode == "missing":
            missing_comparison(root)
        elif mode == "isolation":
            self_verify.verify(SOURCE, Path(tmp) / "docker.json", {}, docker=True)
        elif mode in ("links", "timeout", "latest", "precedence"):
            exercise(root, mode)
            if mode == "precedence":
                exercise(root.parent / "reverse", mode, reverse=True)
        else:
            raise ValueError(mode)
