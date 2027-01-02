"""Replay the CI helper on committed HEAD without switching the caller's checkout."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile


def git(*args):
    return subprocess.check_output(["git", *args], text=True).strip()


def snapshot(output):
    """Check the same files at completion and before producing a summary."""
    digests = {}
    for name in ("vt-plan.json", "vt-report.json", "vt-report.html", "vt-gate.json", "vt-badges/gate.json"):
        path = output / name
        if not path.is_file() or not path.stat().st_size:
            raise ValueError(f"missing or empty {name}")
        with path.open("rb") as stream:
            digests[name] = hashlib.file_digest(stream, "sha256").hexdigest()
    return json.dumps(digests, sort_keys=True).encode("ascii")


def record_completion(output, head, status):
    def record(name):
        data = json.loads((output / name).read_text(encoding="utf-8"))
        if not isinstance(data, dict):
            raise ValueError(f"invalid {name}")
        return data

    gate = record("vt-gate.json")
    if any(item.get("revision") != head for item in (gate, record("vt-plan.json"), record("vt-report.json"))):
        raise ValueError("verification artifacts disagree with HEAD")
    result = gate.get("result")
    if result not in ("PASSED", "FAILED", "INDETERMINATE"):
        raise ValueError("unknown gate decision")
    if record("vt-badges/gate.json").get("message") != result.lower() or status != (0 if result == "PASSED" else 1):
        raise ValueError("verification exit status, gate and badge disagree")
    (output / "completed.json").write_bytes(snapshot(output))


def reserve_run(parent, latest):
    # Another process can reserve the next number after our directory scan.
    while True:
        latest += 1
        output = parent / str(latest)
        try:
            output.mkdir(mode=0o700)
        except FileExistsError:
            continue
        return output


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("command", choices=("verify", "summary"))
    args = parser.parse_args()
    head = git("rev-parse", "--verify", "HEAD")
    parent = Path(git("rev-parse", "--absolute-git-dir")) / "vt-reports" / head
    parent.mkdir(parents=True, exist_ok=True)
    latest = max((int(p.name) for p in parent.iterdir() if p.name.isdecimal() and p.is_dir()), default=0)
    if args.command == "summary" and not latest:
        parser.error("No local verification for HEAD. Run local_verify.py verify first.")
    output = reserve_run(parent, latest) if args.command == "verify" else parent / str(latest)
    helper = Path(__file__).with_name("ci_verify.py").resolve()
    command = [sys.executable, "-B", str(helper), args.command, "--directory", str(output)]
    env = os.environ.copy()
    for name in ("CI_PIPELINE_SOURCE", "GITHUB_EVENT_NAME", "GITHUB_STEP_SUMMARY", "VT_ARTIFACT_URL"):
        env.pop(name, None)
    # Hooks and linked worktrees can export paths that override cwd in Git.
    for name in git("rev-parse", "--local-env-vars").splitlines():
        env.pop(name, None)
    print(f"Verification artifacts: {output}", flush=True)
    if args.command == "summary":
        marker = output / "completed.json"
        try:
            if not marker.is_file() or marker.read_bytes() != snapshot(output):
                raise ValueError("incomplete or changed replay")
        except (OSError, ValueError) as exc:
            parser.error(f"Cannot summarize this run ({exc}). Run local_verify.py verify again.")
        return subprocess.call(command, env=env)

    with tempfile.TemporaryDirectory() as tmp:
        root = Path(tmp) / "project"
        source = git("rev-parse", "--show-toplevel")
        subprocess.run(["git", "clone", "--quiet", "--local", "--no-checkout", "--", source, str(root)],
                       env=env, check=True)
        subprocess.run(["git", "switch", "--quiet", "--detach", head], cwd=root, env=env, check=True)
        status = subprocess.call(command, cwd=root, env=env)
    try:
        record_completion(output, head, status)
    except (OSError, ValueError) as exc:
        parser.error(f"Local verification did not complete ({exc}).")
    return status


if __name__ == "__main__":
    raise SystemExit(main())
