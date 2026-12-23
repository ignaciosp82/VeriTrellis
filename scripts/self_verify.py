"""Verify the current VeriTrellis specs with vt on a disposable Git revision."""

import argparse
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tarfile
import tempfile
import tomllib
import unittest


DOCKER_IMAGE = "python@sha256:5b5fe805d367f8f5a359ded6ab2652b7f9a206453ee6ee789c0045ba6ec15016"
DOCKER_CHECK = ("EXE-006", "EXE-006-01", "docker-boundary")
DOCKER_JUNIT_CHECK = ("EXE-008", "EXE-008-04", "docker-junit")
DOCKER_GROUP_CHECKS = [("EXE-013", "EXE-013-05", f"docker-group-{case}") for case in ("first", "second")]


CONFIGURATION = "verification"
# Commits before #134 keep the self-verification configuration here.
LEGACY_CONFIGURATION = "specs"


def install_configuration(root):
    """Use a revision's self-verification configuration as its veritrellis.toml.

    Evidence records the path of the mapping file, so an older revision gets a
    copy under the current path. Otherwise no check would match across the rename.
    """
    current, legacy = root / CONFIGURATION, root / LEGACY_CONFIGURATION
    moved = not (current / "verification.toml").is_file()
    if moved:
        shutil.copytree(legacy, current)
    text = (current / "verification.toml").read_text(encoding="utf-8")
    if moved:
        text = text.replace(f'"{LEGACY_CONFIGURATION}/', f'"{CONFIGURATION}/')
    (root / "veritrellis.toml").write_text(text, encoding="utf-8")


def standalone_go_profiles(configuration):
    return {name for name, profile in tomllib.loads(configuration).get("profiles", {}).items()
            if profile.get("result_format") == "go-test-json"}


def align_go_profiles(parent, proposed):
    """Run a parent from before #143 with the proposed profiles.

    Its standalone Go profiles used other commands, and evidence belongs to a
    command, so no Go check would match across the migration. The parent keeps
    its own code, requirements and mappings. Later parents keep their profiles.
    """
    text = (proposed / "veritrellis.toml").read_text(encoding="utf-8")
    if standalone_go_profiles((parent / "veritrellis.toml").read_text(encoding="utf-8")) and not standalone_go_profiles(text):
        (parent / "veritrellis.toml").write_text(text, encoding="utf-8")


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
[project]
name = "VeriTrellis"

[paths]
mappings = ["verification/test-mappings.yaml", "examples/isolation/test-mappings.yaml"]

[security]
execution_mode = "docker"
allow_network = false

[profiles.docker-boundary]
selector = "examples/isolation/check.py"
image = "{image}"
command = ["python", "examples/isolation/check.py"]
timeout_seconds = 45

[profiles.docker-junit]
selector = "examples.isolation.junit_check::report_leaves_through_report_dir"
image = "{image}"
command = ["python", "examples/isolation/junit_check.py", "{{report_dir}}"]
result_format = "junit-xml"
timeout_seconds = 45

[reusable_profiles.docker-group]
image = "{image}"
command = ["python", "examples/isolation/group_check.py", "{{report_dir}}"]
result_format = "junit-xml"
timeout_seconds = 45
group_by_command = true

[reusable_profiles.docker-group.checks]
docker-group-first = {{ selector = "examples.isolation.group_check::first_case" }}
docker-group-second = {{ selector = "examples.isolation.group_check::second_case" }}
"""


def worktree_reports(root):
    return sorted(path.relative_to(root) for path in root.rglob("*.xml")
                  if not {".git", ".veritrellis"} & set(path.relative_to(root).parts))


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
    # With reusable scopes configured, vt explains the selector instead.
    unprofiled = sum(reason == "no configured profile" or reason.startswith("unsupported selector ")
                     for reason in exclusions)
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
        f"| Excluded: no configured profile | {unprofiled} |\n\n"
        "See the job log and available report artifacts for details.\n"
    )


def check_live_scan(report, badge):
    """Keep the published security metric tied to the real module scan."""
    scans = [e.get("scan", {}) for req in report["requirements"] for c in req["criteria"]
             if c["id"] == "SEC-005-04" for e in c["evidence_history"]
             if e["current"] and e["profile"] == "go-live" and e["result"] == "PASSED"]
    go = scans[0].get("go", {}) if len(scans) == 1 else {}
    if (go.get("module") != "veritrellis" or go.get("database") != "https://vuln.go.dev"
            or go.get("scanner_version") != "v1.11.0" or not go.get("db_last_modified")
            or badge.get("message") != "compliant"):
        raise RuntimeError("Missing current public govulncheck evidence or inconsistent security badge")


class SelectionTest(unittest.TestCase):
    def test_live_scan(self):
        go = {"module": "veritrellis", "database": "https://vuln.go.dev",
              "scanner_version": "v1.11.0", "db_last_modified": "2026-01-02T00:00:00Z"}
        evidence = {"profile": "go-live", "current": True, "result": "PASSED", "scan": {"go": go}}
        criterion = {"id": "SEC-005-04", "evidence_history": [evidence]}
        report = {"requirements": [{"criteria": [criterion]}]}
        badge = {"message": "compliant"}
        check_live_scan(report, badge)
        with self.assertRaises(RuntimeError):
            check_live_scan(report, {"message": "unavailable"})
        go["database"] = "file:///fixture"
        with self.assertRaises(RuntimeError):
            check_live_scan(report, badge)

    def test_configuration_directory(self):
        settings = '[paths]\nspecifications = ["openspec/specs/**/*.md"]\nmappings = ["{}/test-mappings.yaml"]\n'
        for directory in (CONFIGURATION, LEGACY_CONFIGURATION):
            with self.subTest(directory), tempfile.TemporaryDirectory() as work:
                root = Path(work)
                (root / directory).mkdir()
                (root / directory / "verification.toml").write_text(settings.format(directory), encoding="utf-8")
                (root / directory / "test-mappings.yaml").write_text("requirements: []\n", encoding="utf-8")
                install_configuration(root)
                self.assertEqual((root / "veritrellis.toml").read_text(encoding="utf-8"), settings.format(CONFIGURATION))
                self.assertTrue((root / CONFIGURATION / "test-mappings.yaml").is_file())
                # Checks of the older revision still read their original path.
                self.assertTrue((root / directory / "test-mappings.yaml").is_file())

    def test_go_checks_need_only_a_mapping(self):
        directory = Path(__file__).resolve().parents[1] / CONFIGURATION
        text = (directory / "verification.toml").read_text(encoding="utf-8")
        self.assertEqual(standalone_go_profiles(text), set())
        groups = [group for group in tomllib.loads(text)["reusable_profiles"].values()
                  if group["result_format"] == "go-test-json"]
        self.assertTrue(all(group["group_by_package"] for group in groups))
        mapped = set(re.findall(r"veritrellis/[\w/]+::\w+", (directory / "test-mappings.yaml").read_text(encoding="utf-8")))
        self.assertTrue(mapped)
        for selector in mapped:
            self.assertEqual(sum(selector.startswith(group["match_prefix"]) for group in groups), 1, selector)
        named = {check["selector"] for group in groups for check in group.get("checks", {}).values()}
        self.assertLessEqual(named, mapped)

    def test_parent_before_the_go_migration(self):
        legacy = '[profiles.go]\nresult_format = "go-test-json"\n'
        other = '[profiles.smoke]\nselector = "smoke"\n'
        migrated = other + '[reusable_profiles.go]\nresult_format = "go-test-json"\n'
        later = migrated + 'timeout_seconds = 5\n'
        for parent, proposed, expected in ((legacy, migrated, migrated), (migrated, later, migrated), (legacy, legacy + other, legacy)):
            with self.subTest(parent=parent, proposed=proposed), tempfile.TemporaryDirectory() as work:
                before, after = Path(work) / "parent", Path(work) / "proposed"
                for path, text in ((before, parent), (after, proposed)):
                    path.mkdir()
                    (path / "veritrellis.toml").write_text(text, encoding="utf-8")
                align_go_profiles(before, after)
                self.assertEqual((before / "veritrellis.toml").read_text(encoding="utf-8"), expected)

    def test_container_junit_check_rejects_reports_in_the_worktree(self):
        script = Path(__file__).resolve().parents[1] / "examples/isolation/junit_check.py"
        with tempfile.TemporaryDirectory() as work, tempfile.TemporaryDirectory() as outside:
            def run(report_dir):
                return subprocess.run(
                    [sys.executable, "-B", str(script), str(report_dir)],
                    cwd=work, capture_output=True, text=True,
                    env=dict(os.environ, VT_JUNIT_REPORT_DIR=str(report_dir)))
            inside = Path(work) / "reports"
            inside.mkdir()
            for report_dir, code, failed in ((Path(outside), 0, False), (inside, 1, True)):
                self.assertEqual(run(report_dir).returncode, code)
                report = (report_dir / "isolation.xml").read_text(encoding="utf-8")
                self.assertIn('name="report_leaves_through_report_dir"', report)
                self.assertEqual("<failure" in report, failed)
            self.assertNotEqual(run(Path(outside)).returncode, 0, "a report directory holding a report passed")
            missing = Path(outside) / "missing"
            self.assertNotEqual(run(missing).returncode, 0)
            self.assertFalse(missing.exists())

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
        ], "excluded": [{"reason": "manual review"}, {"reason": "no configured profile"},
                        {"reason": 'unsupported selector "a::b". Check match_prefix for cli-tests or define an explicit profile'}]}
        results = {("REQ-001", "pass", "smoke"): "PASSED", ("REQ-001", "fail", "smoke"): "FAILED"}
        summary = summarize(preview, results, False)
        for expected in (
            "· Failed", "| Selected | 3 |", "| Passed with current evidence | 1 |",
            "| Nonpassing current evidence | 1 |", "| Missing current evidence | 1 |",
            "| Excluded: manual review | 1 |", "| Excluded: no configured profile | 2 |",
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
        for evidence in criterion["evidence_history"]:
            if not evidence["current"]:
                continue
            scan = evidence.get("scan") or {}
            details = [f"{f['package']} {f['version']} · {f['advisory']} · {f['severity']}"
                       for f in scan.get("findings", [])]
            results.append({"title": f"npm · {criterion['title']} ({evidence['profile']})",
                            "result": evidence["result"],
                            "detail": scan.get("error") or " · ".join(details) or criterion["id"]})
    return results


def check_comparison(report, base, head, source_base, source_head, output):
    comparison = report.get("comparison") or {}
    if not base or base == head or (comparison.get("base"), comparison.get("head")) != (base, head):
        raise RuntimeError("Missing or incorrect self-verification comparison")
    if not any(c.get("base_evidence") and c.get("head_evidence") for c in comparison["checks"]):
        raise RuntimeError("No shared check has evidence on both revisions")
    provenance = {"base": {"source": source_base, "snapshot": base},
                  "head": {"source": source_head, "snapshot": head}}
    output.write_text(json.dumps(provenance, indent=2) + "\n", encoding="utf-8")


def verify(source, output, run_data, docker=False, pilots=False, compare_parent=False):
    with tempfile.TemporaryDirectory(prefix="vt-self-verify-") as directory:
        scratch = Path(directory)
        root = scratch / "project"
        root.mkdir()
        directories = ("cmd", "docs", "examples", "internal", "openspec/specs", "openspec/changes", "scripts")
        files = ("go.mod", "go.sum", "README.md", "ROADMAP.md")
        # Older base revisions may lack these root files.
        optional_files = ("LICENSE", "PRIVACY.md", "DESIGN.md")
        for name in (*directories, CONFIGURATION):
            shutil.copytree(source / name, root / name, ignore=shutil.ignore_patterns("__pycache__"))
        for name in (*files, *optional_files):
            shutil.copy2(source / name, root / name)
        if docker:
            (root / "veritrellis.toml").write_text(docker_configuration(), encoding="utf-8")
        else:
            install_configuration(root)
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

        def snapshot(label):
            git("add", "--force", "--all", "--", ".", ":(exclude).veritrellis")
            git("-c", "user.name=ignaciosp82", "-c", "user.email=5981108+ignaciosp82@users.noreply.github.com",
                "-c", "commit.gpgsign=false", "commit", "--allow-empty", "-qm", label)
            return subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=root, text=True).strip()

        def revision(ref):
            return subprocess.check_output(["git", "rev-parse", "--verify", ref], cwd=source, text=True).strip()

        if compare_parent:
            source_base, source_head = revision("HEAD^1"), revision("HEAD")
            proposed = scratch / "proposed"
            root.rename(proposed)
            archive = scratch / "base.tar"
            optional_paths = subprocess.check_output(
                ["git", "ls-tree", "--name-only", source_base, "--",
                 *optional_files, CONFIGURATION, LEGACY_CONFIGURATION], cwd=source, text=True
            ).splitlines()
            subprocess.run(["git", "archive", "-o", archive, source_base, "--", *directories, *files, *optional_paths],
                           cwd=source, check=True)
            with tarfile.open(archive) as base_tree:
                base_tree.extractall(root, filter="data")
            install_configuration(root)
            align_go_profiles(root, proposed)

        git("init", "--quiet")
        git("config", "--local", "core.autocrlf", "false")
        if compare_parent:
            base = snapshot("Base " + source_base)
            vt("init")
            vt("requirements", "import", "--apply")
            plan = json.loads(vt("verify", "--all", "--dry-run", "--format", "json"))
            approved_checks(plan)
            baseline = invoke_vt("verify", "--all", "--approve", plan["approval"])
            if baseline.returncode not in (0, 1):
                raise RuntimeError(baseline.stdout + baseline.stderr)
            # Keep the same worktree path and database to match verification fingerprints.
            previous = scratch / "previous"
            root.rename(previous)
            proposed.rename(root)
            for name in (".git", ".veritrellis"):
                (previous / name).rename(root / name)
        head = snapshot("Head " + source_head if compare_parent else "Self-verification snapshot")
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
        if docker and sorted(checks) != [DOCKER_CHECK, DOCKER_JUNIT_CHECK, *DOCKER_GROUP_CHECKS]:
            raise RuntimeError(f"unexpected Docker verification plan: {checks}")
        if docker and sum(len(check.get("group", [])) == 2 for check in preview["checks"]) != 2:
            raise RuntimeError("the Docker checks of one command were not grouped")

        reports_before = worktree_reports(root)
        execution_error = None
        try:
            print(vt("verify", "--all", "--approve", preview["approval"]), end="", flush=True)
        except RuntimeError as error:
            execution_error = error

        report_text = vt("report", "--format", "json")
        report = json.loads(report_text)
        output.write_text(report_text, encoding="utf-8")
        if compare_parent:
            check_comparison(report, base, head, source_base, source_head,
                             output.with_name(output.stem + "-revisions.json"))
        run_data["results"] = current_results(report)
        run_data["counts"] = report["summary"]["criterion_states"]
        html_args = ["report", "--format", "html"]
        if pilots:
            path = scratch / "pilots.json"
            cards = pilot_results(output.parent)
            receipts = json.loads((root / "verification/pilot-receipts.json").read_text(encoding="utf-8"))
            for scenario, receipt in receipts.items():
                jobs = receipt["jobs"]
                version = jobs[0]["package"].split("_")[1]
                provider = "GitHub Actions" if "run" in jobs[0] else "GitLab CE"
                cards.append({"title": f"{provider} · {scenario}", "result": "RECORDED",
                              "detail": f"Release v{version} · {len(jobs)} jobs · {jobs[0]['time'][:10]}"})
            if compare_parent:
                cards.append({"title": "Source commits", "result": "COMPARED",
                              "detail": source_base[:12] + " → " + source_head[:12]})
            path.write_text(json.dumps(cards), encoding="utf-8")
            html_args.extend(["--pilots", str(path)])
        output.with_suffix(".html").write_text(vt(*html_args), encoding="utf-8")
        if compare_parent:
            vt("badges", "--base", base, "--policy", "verification/badge-policy.toml",
               "--output", str(scratch / "badges"), "--report-url", "../" + output.with_suffix(".html").name)
            shutil.copytree(scratch / "badges", output.parent / "badges", dirs_exist_ok=True)
        if execution_error is not None:
            raise execution_error
        check_selected(checks, run_data["results"])
        if compare_parent and not docker:
            check_live_scan(report, json.loads((scratch / "badges/security.json").read_text(encoding="utf-8")))
        if not docker:
            retained = scratch / "missing-comparison"
            if retained.is_dir():
                shutil.copytree(retained, output.parent / retained.name, dirs_exist_ok=True)
            check_coverage(report, json.loads((root / "verification/coverage-gaps.json").read_text(encoding="utf-8")))
        else:
            criterion = next(
                criterion for item in report["requirements"] if item["id"] == DOCKER_CHECK[0]
                for criterion in item["criteria"] if criterion["id"] == DOCKER_CHECK[1]
            )
            if criterion["state"] != "VERIFIED" or (root / "container-only.txt").exists():
                raise RuntimeError("Docker criterion was not verified or container output reached the host")
            if worktree_reports(root) != reports_before:
                raise RuntimeError("a JUnit XML report from the container reached the worktree")
        print(f"Verified {len(checks)} configured checks with current passing evidence.")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--test-selection", action="store_true")
    parser.add_argument("--report", type=Path)
    parser.add_argument("--compare-parent", action="store_true", help="verify the first parent before HEAD")
    parser.add_argument("--pilots", action="store_true", help="include CI pilot artifacts next to the report")
    parser.add_argument("--docker", action="store_true", help="run the Docker isolation scenario")
    args = parser.parse_args()
    if args.test_selection:
        unittest.main(argv=[__file__])
    elif args.report:
        run_data = {"preview": {}, "results": {}}
        passed = False
        try:
            verify(Path(__file__).resolve().parents[1], args.report.resolve(), run_data, args.docker,
                   args.pilots, args.compare_parent)
            passed = True
        finally:
            if summary_path := os.environ.get("GITHUB_STEP_SUMMARY"):
                with Path(summary_path).open("a", encoding="utf-8") as summary:
                    summary.write(summarize(run_data["preview"], run_data["results"], passed, run_data.get("counts")))
    else:
        parser.error("--report is required")
