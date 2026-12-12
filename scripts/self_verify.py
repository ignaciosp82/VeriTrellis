"""Verify the current VeriTrellis specs with vt on a disposable Git revision."""

import argparse
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile
import tomllib
import unittest


DOCKER_IMAGE = "python@sha256:5b5fe805d367f8f5a359ded6ab2652b7f9a206453ee6ee789c0045ba6ec15016"
DOCKER_CHECK = ("EXE-006", "EXE-006-01", "docker-boundary")


def docker_configuration():
    inspect = ["docker", "image", "inspect", "--format", "{{.Id}}", DOCKER_IMAGE]
    cached = subprocess.run(inspect, capture_output=True, text=True)
    if cached.returncode:
        subprocess.run(["docker", "pull", DOCKER_IMAGE], check=True)
        image = subprocess.check_output(inspect, text=True).strip()
    else:
        image = cached.stdout.strip()
    if not re.fullmatch(r"sha256:[0-9a-f]{64}", image):
        raise RuntimeError(f"unexpected local Docker image ID: {image}")
    return f"""
[paths]
mappings = ["specs/test-mappings.yaml"]

[security]
execution_mode = "docker"
allow_network = false

[profiles.docker-boundary]
selector = "examples/isolation/check.py"
image = "{image}"
command = ["python", "examples/isolation/check.py"]
timeout_seconds = 45
"""


def select_checks(requirement, profiles):
    selected, excluded = [], []
    for criterion in requirement.get("criteria") or []:
        scope = (requirement["id"], criterion["id"])
        if criterion.get("manual_sources"):
            excluded.append((*scope, "manual review"))
        for selector in dict.fromkeys(link["selector"] for link in criterion.get("tests", [])):
            names = profiles.get(selector, [])
            if names:
                selected.extend((*scope, name) for name in names)
            else:
                excluded.append((*scope, f"no profile for {selector}"))
    return selected, excluded


class SelectionTest(unittest.TestCase):
    def test_selects_configured_profiles(self):
        item = {"id": "REQ-001", "criteria": [
            {"id": "SC-001", "tests": [{"selector": "test"}, {"selector": "test"}]},
            {"id": "SC-002", "manual_sources": ["mapping.yaml"]},
            {"id": "SC-003", "tests": [{"selector": "unconfigured"}]},
        ]}
        selected, excluded = select_checks(item, {"test": ["first", "second"]})
        self.assertEqual(selected, [("REQ-001", "SC-001", "first"), ("REQ-001", "SC-001", "second")])
        self.assertEqual(excluded, [
            ("REQ-001", "SC-002", "manual review"),
            ("REQ-001", "SC-003", "no profile for unconfigured"),
        ])


def verify(source, output, docker=False):
    with tempfile.TemporaryDirectory(prefix="vt-self-verify-") as directory:
        scratch = Path(directory)
        root = scratch / "project"
        root.mkdir()
        for name in ("cmd", "examples", "internal", "openspec/specs", "scripts", "specs"):
            shutil.copytree(source / name, root / name, ignore=shutil.ignore_patterns("__pycache__"))
        for name in ("go.mod", "go.sum"):
            shutil.copy2(source / name, root / name)
        if docker:
            (root / "veritrellis.toml").write_text(docker_configuration(), encoding="utf-8")
        else:
            shutil.copy2(root / "specs/verification.toml", root / "veritrellis.toml")
        binary = scratch / ("vt.exe" if os.name == "nt" else "vt")
        subprocess.run(["go", "build", "-mod=readonly", "-o", str(binary), "./cmd/vt"],
                       cwd=root, env=dict(os.environ, CGO_ENABLED="0"), check=True)

        def git(*args):
            subprocess.run(["git", *args], cwd=root, check=True)

        def vt(*args):
            result = subprocess.run(
                [str(binary), *args], cwd=root, text=True, capture_output=True,
                env=dict(os.environ, VT_HOST_ONLY="should not enter the container") if docker else None,
            )
            if result.returncode:
                raise RuntimeError(f"vt {' '.join(args)} failed:\n{result.stdout}{result.stderr}")
            return result.stdout

        git("init", "--quiet")
        git("config", "--local", "core.autocrlf", "false")
        git("add", "--force", ".")
        git("-c", "user.name=VeriTrellis", "-c", "user.email=vt@example.test",
            "-c", "commit.gpgsign=false", "commit", "-qm", "Self-verification snapshot")
        if docker:
            with (root / ".git/info/exclude").open("a", encoding="utf-8") as exclude:
                exclude.write("\n/host-only.txt\n")
            (root / "host-only.txt").write_text("outside Docker\n", encoding="utf-8")

        vt("init")
        vt("requirements", "import", "--apply")
        config = tomllib.loads((root / "veritrellis.toml").read_text(encoding="utf-8"))
        profiles = {}
        for name, profile in config["profiles"].items():
            profiles.setdefault(profile["selector"], []).append(name)
        checks, exclusions = [], []
        status = json.loads(vt("status", "--format", "json"))
        for entry in status["requirements"]:
            if docker and entry["id"] != DOCKER_CHECK[0]:
                continue
            item = json.loads(vt("requirement", "--format", "json", entry["id"]))
            selected, excluded = select_checks(item, profiles)
            checks.extend(selected)
            exclusions.extend(excluded)
        if not checks:
            raise RuntimeError("no configured checks selected")
        if docker and checks != [DOCKER_CHECK]:
            raise RuntimeError(f"unexpected Docker verification plan: {checks}")

        failures = []
        for requirement, criterion, profile in checks:
            args = ("verify", "--requirement", requirement, "--criterion", criterion, "--profile", profile)
            print(f"Checking {requirement} / {criterion} [{profile}]", flush=True)
            try:
                plan = json.loads(vt(*args, "--dry-run", "--format", "json"))
                vt(*args, "--approve", plan["approval"])
            except (RuntimeError, ValueError, KeyError) as error:
                print(error, flush=True)
                failures.append((requirement, criterion, profile))

        report_text = vt("report", "--format", "json")
        report = json.loads(report_text)
        output.write_text(report_text, encoding="utf-8")
        current = {
            (item["id"], criterion["id"], evidence["profile"])
            for item in report["requirements"]
            for criterion in item["criteria"]
            for check in criterion["checks"]
            for evidence in check["evidence"]
            if evidence["result"] == "PASSED"
        }
        exclusions_path = output.with_name("self-verification-exclusions.json")
        exclusions_path.write_text(json.dumps(exclusions, indent=2) + "\n", encoding="utf-8")
        for requirement, criterion, reason in exclusions:
            print(f"Excluded {requirement} / {criterion}: {reason}")
        if failures or (missing := set(checks) - current):
            raise RuntimeError(f"self-verification incomplete: {failures or sorted(missing)}")
        if docker:
            criterion = next(
                criterion for item in report["requirements"] if item["id"] == DOCKER_CHECK[0]
                for criterion in item["criteria"] if criterion["id"] == DOCKER_CHECK[1]
            )
            if criterion["state"] != "VERIFIED" or (root / "container-only.txt").exists():
                raise RuntimeError("Docker criterion was not verified or container output reached the host")
        print(f"Verified {len(checks)} configured checks with current passing evidence.")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--test-selection", action="store_true")
    parser.add_argument("--report", type=Path)
    parser.add_argument("--docker", action="store_true", help="run the Docker isolation scenario")
    args = parser.parse_args()
    if args.test_selection:
        unittest.main(argv=[__file__])
    elif args.report:
        verify(Path(__file__).resolve().parents[1], args.report.resolve(), args.docker)
    else:
        parser.error("--report is required")
