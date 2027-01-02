"""Replay the CI helper on committed HEAD without switching the caller's checkout."""

import argparse
import os
from pathlib import Path
import subprocess
import sys
import tempfile


def git(*args):
    return subprocess.check_output(["git", *args], text=True).strip()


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
    run = latest + 1 if args.command == "verify" else latest
    output = parent / str(run)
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
        return subprocess.call(command, env=env)

    output.mkdir(mode=0o700)
    with tempfile.TemporaryDirectory() as tmp:
        root = Path(tmp) / "project"
        source = git("rev-parse", "--show-toplevel")
        subprocess.run(["git", "clone", "--quiet", "--local", "--no-checkout", "--", source, str(root)],
                       env=env, check=True)
        subprocess.run(["git", "switch", "--quiet", "--detach", head], cwd=root, env=env, check=True)
        return subprocess.call(command, cwd=root, env=env)


if __name__ == "__main__":
    raise SystemExit(main())
