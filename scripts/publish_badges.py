"""Publish the self-verification artifact from a clean checkout of main."""
import json
import os
from pathlib import Path
import re
import subprocess
import xml.etree.ElementTree as ET

ACCOUNT = "ignaciosp82"
EMAIL = "5981108+ignaciosp82@users.noreply.github.com"
BADGES = ("verification", "requirements", "criteria", "direct-tests", "regressions", "gate")
RUNS = "https://github.com/ignaciosp82/VeriTrellis/actions/runs/"


def git(root, *args):
    return subprocess.check_output(["git", *args], cwd=root, text=True).strip()


def snapshot(artifact, sha):
    def read(name):
        return json.loads((artifact / name).read_text(encoding="utf-8"))

    head = read("self-verification-revisions.json")["head"]
    report = read("self-verification.json")
    if head["source"] != sha or not report["revision"] or head["snapshot"] != report["revision"]:
        raise ValueError("Artifact revision mismatch")
    if not (artifact / "self-verification.html").stat().st_size:
        raise ValueError("Empty HTML report")
    images = {}
    for name in BADGES:
        badge = read(f"badges/{name}.json")
        image = (artifact / "badges" / f"{name}.svg").read_bytes()
        svg = ET.fromstring(image)
        if svg.get("aria-label") != f"{badge['label']}: {badge['message']}":
            raise ValueError(f"Inconsistent badge: {name}")
        images[f"docs/badges/{name}.svg"] = image
    return images


def publish(root, artifact, sha, run_id):
    if not re.fullmatch(r"[0-9]+", run_id):
        raise ValueError("Invalid run ID")
    if git(root, "rev-parse", "HEAD") != sha or git(root, "status", "--porcelain"):
        raise ValueError("Expected a clean checkout of the verified revision")
    if git(root, "ls-remote", "--exit-code", "origin", "refs/heads/main").split()[0] != sha:
        print("A newer revision is available on main. Skipping this snapshot.")
        return
    images = snapshot(artifact, sha)
    readme = root / "README.md"
    updated, count = re.subn(r"(?m)^\[vt-run\]: " + re.escape(RUNS) + r"\d+$",
                             "[vt-run]: " + RUNS + run_id, readme.read_text(encoding="utf-8"))
    if count != 1:
        raise ValueError("Expected one README run reference")
    readme.write_text(updated, encoding="utf-8")
    for path, data in images.items():
        (root / path).write_bytes(data)
    git(root, "add", "--", "README.md", *images)
    if not git(root, "diff", "--cached", "--name-only"):
        return
    git(root, "-c", f"user.name={ACCOUNT}", "-c", f"user.email={EMAIL}",
        "-c", "commit.gpgsign=false", "commit", "-m", f"Refresh verification badges for {sha[:12]} [skip ci]")
    git(root, "push", "origin", "HEAD:refs/heads/main")


if __name__ == "__main__":
    if os.environ["GITHUB_EVENT_NAME"] != "push" or os.environ["GITHUB_REF"] != "refs/heads/main":
        raise SystemExit("Expected a push to main")
    if os.environ["GITHUB_REPOSITORY"] != "ignaciosp82/VeriTrellis":
        raise SystemExit("Unexpected repository")
    if not os.getenv("GH_TOKEN"):
        raise SystemExit("Set the VT_BADGES_TOKEN Actions secret for ignaciosp82")
    if subprocess.check_output(["gh", "api", "user", "--jq", ".login"], text=True).strip() != ACCOUNT:
        raise SystemExit("Expected a token for ignaciosp82")
    git(Path.cwd(), "config", "--local", "credential.https://github.com.helper", "!gh auth git-credential")
    publish(Path.cwd(), Path(os.environ["RUNNER_TEMP"]) / "publication",
            os.environ["GITHUB_SHA"], os.environ["GITHUB_RUN_ID"])
