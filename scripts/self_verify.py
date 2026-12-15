"""Verify the current VeriTrellis specs with vt on a disposable Git revision."""

import argparse
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile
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


def approved_checks(preview):
    checks = [
        (check["requirement"], check["criterion"], check["profile"])
        for check in preview["checks"]
    ]
    if not checks or not preview.get("approval") or preview["blocked"]:
        raise RuntimeError("no runnable full verification batch")
    return checks


def current_results(report):
    return {
        (item["id"], criterion["id"], evidence["profile"]): evidence["result"]
        for item in report["requirements"]
        for criterion in item["criteria"]
        for check in criterion["checks"]
        for evidence in check["evidence"]
    }


def check_selected(checks, results):
    incomplete = [check for check in checks if results.get(check) != "PASSED"]
    if incomplete:
        raise RuntimeError(f"self-verification incomplete: {incomplete}")


def check_coverage(report, gaps):
    states = {(item["id"], criterion["id"]): criterion["state"]
              for item in report["requirements"] for criterion in item["criteria"]}
    pending = {key for key, state in states.items() if state == "PENDING"}
    invalid = {key for key, state in states.items() if state not in {"VERIFIED", "PENDING"}}
    expected = {(key.rsplit("-", 1)[0], key) for key in gaps}
    if not states or invalid or expected != pending:
        raise RuntimeError(f"coverage drift: unreviewed={sorted(pending - expected)}, "
                           f"resolved or removed={sorted(expected - pending)}, failed={sorted(invalid)}")


def summarize(preview, results, passed, counts=None):
    checks = [
        (check["requirement"], check["criterion"], check["profile"])
        for check in preview.get("checks", [])
    ]
    outcomes = [results.get(check) for check in checks]
    exclusions = [check["reason"] for check in preview.get("excluded", [])]
    missing = outcomes.count(None)
    passing = outcomes.count("PASSED")
    coverage = ""
    if counts:
        coverage = (f"**Verified criteria: {counts['VERIFIED']}/{sum(counts.values())}** "
                    f"({counts['PENDING']} pending, {counts['FAILED']} failed)\n\n")
    return (
        f"### VeriTrellis selected checks · {'Passed' if passed else 'Failed'}\n\n"
        f"{coverage}"
        "| Check outcome | Count |\n| --- | ---: |\n"
        f"| Selected | {len(checks)} |\n"
        f"| Passed with current evidence | {passing} |\n"
        f"| Nonpassing current evidence | {len(checks) - missing - passing} |\n"
        f"| Missing current evidence | {missing} |\n"
        f"| Blocked during preview | {len(preview.get('blocked', []))} |\n"
        f"| Excluded: manual review | {exclusions.count('manual review')} |\n"
        f"| Excluded: no mapped tests | {exclusions.count('no mapped tests')} |\n"
        f"| Excluded: no configured profile | {exclusions.count('no configured profile')} |\n\n"
        "See the job log and available report artifacts for details.\n"
    )


class SelectionTest(unittest.TestCase):
    def test_selected_checks_require_current_passing_results(self):
        key = ("T-001", "T-001-01", "smoke")
        for result in (None, "FAILED", "SKIPPED", "TIMEOUT", "ERROR"):
            with self.assertRaisesRegex(RuntimeError, "T-001-01"):
                check_selected([key], {} if result is None else {key: result})
        check_selected([key], {key: "PASSED"})

    def test_coverage_inventory(self):
        criterion = {"id": "T-001-01", "state": "PENDING"}
        report = {"requirements": [{"id": "T-001", "criteria": [criterion]}]}
        gaps = {"T-001-01": "needs a test"}
        check_coverage(report, gaps)
        with self.assertRaisesRegex(RuntimeError, "T-001-01"):
            check_coverage(report, {})
        for state in ("VERIFIED", "FAILED"):
            criterion["state"] = state
            with self.assertRaisesRegex(RuntimeError, "T-001-01"):
                check_coverage(report, gaps)
        counts = {"VERIFIED": 1, "PENDING": 1, "FAILED": 0}
        self.assertIn("Verified criteria: 1/2", summarize({}, {}, True, counts))

    def test_requires_an_approvable_batch(self):
        preview = {"checks": [{"requirement": "REQ-001", "criterion": "SC-001", "profile": "smoke"}],
                   "approval": "digest", "blocked": []}
        self.assertEqual(approved_checks(preview), [("REQ-001", "SC-001", "smoke")])
        for invalid in (dict(preview, checks=[]), dict(preview, approval=""),
                        dict(preview, blocked=[{"reason": "unavailable"}])):
            with self.assertRaises(RuntimeError):
                approved_checks(invalid)

    def test_summary_distinguishes_failure_from_missing_evidence(self):
        preview = {"checks": [
            {"requirement": "REQ-001", "criterion": criterion, "profile": "smoke"}
            for criterion in ("pass", "fail", "missing")
        ], "excluded": [{"reason": "manual review"}]}
        results = {("REQ-001", "pass", "smoke"): "PASSED", ("REQ-001", "fail", "smoke"): "FAILED"}
        summary = summarize(preview, results, False)
        for expected in (
            "· Failed", "| Selected | 3 |", "| Passed with current evidence | 1 |",
            "| Nonpassing current evidence | 1 |", "| Missing current evidence | 1 |",
            "| Excluded: manual review | 1 |",
        ):
            self.assertIn(expected, summary)


def pilot_results(directory):
    def read(name):
        return json.loads((directory / name).read_text(encoding="utf-8"))

    results = []
    for case in ("missing-base", "missing-head", "regression", "recovery"):
        gate = read(f"quality-gates/{case}.json")
        metrics = [f"{rule['name']} = {rule['observed']} ({rule['result']})"
                   for rule in gate["rules"]]
        results.append({"title": f"JavaScript · {case}", "result": gate["result"],
                        "detail": " · ".join([gate["revision"][:8], *metrics])})
    for criterion in read("dependency-scan/vt.json")["requirements"][0]["criteria"]:
        evidence = criterion["evidence_history"][0]
        record = read(f"dependency-scan/{evidence['profile']}.json")
        details = [f"{v['name']} {v['version']} · {v['advisory']} · {v['severity']}"
                   for v in record.get("violations", [])]
        results.append({"title": "npm · " + criterion["title"], "result": evidence["result"],
                        "detail": record.get("error") or " · ".join(details) or criterion["id"]})
    return results


def verify(source, output, run_data, docker=False, pilots=False):
    with tempfile.TemporaryDirectory(prefix="vt-self-verify-") as directory:
        scratch = Path(directory)
        root = scratch / "project"
        root.mkdir()
        for name in ("cmd", "docs", "examples", "internal", "openspec/specs", "openspec/changes", "scripts", "specs"):
            shutil.copytree(source / name, root / name, ignore=shutil.ignore_patterns("__pycache__"))
        for name in ("go.mod", "go.sum", "README.md", "ROADMAP.md"):
            shutil.copy2(source / name, root / name)
        if docker:
            (root / "veritrellis.toml").write_text(docker_configuration(), encoding="utf-8")
        else:
            shutil.copy2(root / "specs/verification.toml", root / "veritrellis.toml")
            (scratch / "missing-comparison").mkdir()
        binary = scratch / ("vt.exe" if os.name == "nt" else "vt")
        subprocess.run(["go", "build", "-mod=readonly", "-o", str(binary), "./cmd/vt"],
                       cwd=root, env=dict(os.environ, CGO_ENABLED="0"), check=True)

        def git(*args):
            subprocess.run(["git", *args], cwd=root, check=True)

        env = dict(os.environ, PATH=str(scratch) + os.pathsep + os.environ["PATH"])
        if docker:
            env["VT_HOST_ONLY"] = "should not enter the container"

        def invoke_vt(*args):
            return subprocess.run(
                [str(binary), *args], cwd=root, text=True, capture_output=True,
                env=env,
            )
        def vt(*args):
            result = invoke_vt(*args)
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
        preview_result = invoke_vt("verify", "--all", "--dry-run", "--format", "json")
        if preview_result.stdout:
            run_data["preview"] = json.loads(preview_result.stdout)
        preview = run_data["preview"]
        exclusions_path = output.with_name(output.stem + "-exclusions.json")
        exclusions_path.write_text(json.dumps(preview.get("excluded", []), indent=2) + "\n", encoding="utf-8")
        if preview_result.returncode:
            raise RuntimeError(f"vt batch preview failed:\n{preview_result.stdout}{preview_result.stderr}")
        checks = approved_checks(preview)
        if docker and checks != [DOCKER_CHECK]:
            raise RuntimeError(f"unexpected Docker verification plan: {checks}")

        execution_error = None
        try:
            print(vt("verify", "--all", "--approve", preview["approval"]), end="", flush=True)
        except RuntimeError as error:
            execution_error = error

        report_text = vt("report", "--format", "json")
        report = json.loads(report_text)
        output.write_text(report_text, encoding="utf-8")
        run_data["results"] = current_results(report)
        run_data["counts"] = report["summary"]["criterion_states"]
        html_args = ["report", "--format", "html"]
        if pilots:
            path = scratch / "pilots.json"
            path.write_text(json.dumps(pilot_results(output.parent)), encoding="utf-8")
            html_args.extend(["--pilots", str(path)])
        output.with_suffix(".html").write_text(vt(*html_args), encoding="utf-8")
        if execution_error is not None:
            raise execution_error
        check_selected(checks, run_data["results"])
        if not docker:
            retained = scratch / "missing-comparison"
            if retained.is_dir():
                shutil.copytree(retained, output.parent / retained.name, dirs_exist_ok=True)
            check_coverage(report, json.loads((root / "specs/coverage-gaps.json").read_text(encoding="utf-8")))
        else:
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
    parser.add_argument("--pilots", action="store_true", help="include CI pilot artifacts next to the report")
    parser.add_argument("--docker", action="store_true", help="run the Docker isolation scenario")
    args = parser.parse_args()
    if args.test_selection:
        unittest.main(argv=[__file__])
    elif args.report:
        run_data = {"preview": {}, "results": {}}
        passed = False
        try:
            verify(Path(__file__).resolve().parents[1], args.report.resolve(), run_data, args.docker, args.pilots)
            passed = True
        finally:
            if summary_path := os.environ.get("GITHUB_STEP_SUMMARY"):
                with Path(summary_path).open("a", encoding="utf-8") as summary:
                    summary.write(summarize(run_data["preview"], run_data["results"], passed, run_data.get("counts")))
    else:
        parser.error("--report is required")
