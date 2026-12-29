"""Compare standalone and grouped runs of the same checks with a built vt.

The fixture mode generates a project with Go, pytest and JUnit XML tests that
pass, fail and skip. It requires the same result for every check with standalone
profiles, with groups and with --isolated, and it exercises single and changed
runs, stale approvals and history. Without --quick it also measures both layouts.

The repository mode measures the Go checks of this repository with the
configuration of an older revision and with the current one.
"""

import argparse
import importlib.util
import json
import os
from pathlib import Path
import platform
import re
import shutil
import statistics
import subprocess
import sys
import tempfile
import threading
import time
import tomllib


SETTINGS = """[project]
name = "benchmark"

[paths]
mappings = ["mapping.yaml"]

[security]
execution_mode = "local"
allow_network = true
"""


def tree_memory(root):
    """Resident memory of a process and its descendants, from /proc."""
    parents, sizes = {}, {}
    for entry in Path("/proc").iterdir():
        if not entry.name.isdigit():
            continue
        try:
            fields = (entry / "stat").read_text().rpartition(")")[2].split()
        except OSError:
            continue
        parents[int(entry.name)], sizes[int(entry.name)] = int(fields[1]), int(fields[21])
    children = {}
    for pid, parent in parents.items():
        children.setdefault(parent, []).append(pid)
    total, pending = 0, [root]
    while pending:
        pid = pending.pop()
        total += sizes.get(pid, 0)
        pending.extend(children.get(pid, []))
    return total * os.sysconf("SC_PAGE_SIZE")


class Project:
    def __init__(self, vt, root):
        self.binary, self.root, self.env = str(vt), root, dict(os.environ)

    def git(self, *args):
        subprocess.run(["git", "-c", "user.name=benchmark", "-c", "user.email=benchmark@example.test",
                        "-c", "commit.gpgsign=false", *args], cwd=self.root, check=True, capture_output=True)

    def start(self):
        (self.root / ".gitignore").write_text(".veritrellis/\n__pycache__/\n", encoding="utf-8")
        self.git("init", "--quiet")
        self.git("config", "core.autocrlf", "false")
        self.commit("Fixture")
        self.vt("init")
        self.vt("requirements", "import", "--apply")

    def commit(self, message):
        self.git("add", "--all")
        self.git("commit", "--allow-empty", "--quiet", "-m", message)
        return subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=self.root, text=True).strip()

    def use(self, configuration, message):
        (self.root / "veritrellis.toml").write_text(configuration, encoding="utf-8")
        return self.commit(message)

    def vt(self, *args, fails=False):
        result = subprocess.run([self.binary, *args], cwd=self.root, env=self.env, text=True,
                                encoding="utf-8", capture_output=True)
        if (result.returncode != 0) != fails and fails is not None:
            raise RuntimeError(f"vt {' '.join(args)} returned {result.returncode}:\n{result.stdout[-4000:]}{result.stderr[-4000:]}")
        return result.stdout + (result.stderr if fails else "")

    def preview(self, *selection):
        plan = json.loads(self.vt("verify", *selection, "--dry-run", "--format", "json"))
        if not plan["checks"] or plan.get("blocked") or not plan.get("approval"):
            raise RuntimeError(f"no runnable checks for {selection}")
        return plan

    def run(self, *selection):
        """Approve a selection and measure the run that follows."""
        approval = self.preview(*selection)["approval"]
        peak, done = [0], threading.Event()
        with tempfile.TemporaryFile("w+", encoding="utf-8") as output:
            start = time.monotonic()
            process = subprocess.Popen([self.binary, "verify", *selection, "--approve", approval],
                                       cwd=self.root, env=self.env, stdout=output, stderr=subprocess.STDOUT)

            def sample():
                while not done.wait(0.1):
                    peak[0] = max(peak[0], tree_memory(process.pid))

            sampler = threading.Thread(target=sample) if sys.platform == "linux" else None
            if sampler:
                sampler.start()
            process.wait()
            elapsed = time.monotonic() - start
            done.set()
            if sampler:
                sampler.join()
            output.seek(0)
            text = output.read()
        summary = re.search(r"Ran (\d+) distinct check commands? for (\d+) checks?", text)
        if not summary:
            raise RuntimeError("the run did not finish:\n" + text[-4000:])
        return {"commands": int(summary[1]), "checks": int(summary[2]), "seconds": round(elapsed, 6),
                "peak_mib": round(peak[0] / 2**20) if sampler else None}

    def results(self):
        report = json.loads(self.vt("report", "--format", "json"))
        return {(criterion["id"], check["selector"]): sorted(item["result"] for item in check["evidence"])
                for item in report["requirements"] for criterion in item["criteria"] for check in criterion["checks"]}


def fixture(root, packages, tests, with_pytest, split):
    """Write the sources and return the checks as (kind, selector, expected, owner)."""
    checks = []
    (root / "go.mod").write_text("module example.org/bench\n\ngo 1.22\n", encoding="utf-8")
    for number in range(packages):
        name = f"pkg{number:02d}"
        (root / name).mkdir()
        (root / name / "code.go").write_text(f"package {name}\n\nfunc Double(n int) int {{ return 2 * n }}\n", encoding="utf-8")
        source = [f'package {name}\n\nimport "testing"\n']
        # In the full mode one package exceeds the limit of 64 cases, so its group is split.
        for index in range(max(tests, 70) if split and number == 1 else tests):
            expected = {(0, 1): "FAILED", (0, 2): "SKIPPED"}.get((number, index), "PASSED")
            body = {"FAILED": 't.Fatal("expected failure")', "SKIPPED": 't.Skip("expected skip")',
                    "PASSED": f'if Double({index}) != {2 * index} {{ t.Fatal("wrong result") }}'}[expected]
            source.append(f"func TestCase{index:03d}(t *testing.T) {{ {body} }}\n")
            checks.append(("go", f"example.org/bench/{name}::TestCase{index:03d}", expected, name))
        (root / name / "code_test.go").write_text("\n".join(source), encoding="utf-8")
    if with_pytest:
        (root / "tests").mkdir()
        source = ["import pytest\n"]
        for index in range(tests):
            expected = {1: "FAILED", 2: "SKIPPED"}.get(index, "PASSED")
            body = {"FAILED": "assert False", "SKIPPED": 'pytest.skip("expected skip")', "PASSED": "assert True"}[expected]
            source.append(f"def test_case_{index:03d}():\n    {body}\n")
            checks.append(("pytest", f"tests/test_bench.py::test_case_{index:03d}", expected, "pytest"))
        (root / "tests/test_bench.py").write_text("\n".join(source), encoding="utf-8")
    (root / "junit_report.py").write_text('''import pathlib, sys
suite, count = sys.argv[2], int(sys.argv[3])
cases = "".join(f'<testcase classname="{suite}" name="case{i:03d}"/>' for i in range(count))
if suite == "broken":
    cases = '<testcase classname="broken" name="case000"><failure message="expected"/></testcase>'
pathlib.Path(sys.argv[1], "report.xml").write_text(f"<testsuite>{cases}</testsuite>")
sys.exit(suite == "broken")
''', encoding="utf-8")
    checks += [("junit", f"suite::case{index:03d}", "PASSED", "junit") for index in range(tests)]
    checks.append(("junit", "broken::case000", "FAILED", "junit"))

    owners = list(dict.fromkeys(check[3] for check in checks))
    spec, mapping = ["## Requirements\n"], ["requirements:"]
    criteria = {}
    for number, owner in enumerate(owners, 1):
        requirement = f"BEN-{number:03d}"
        spec.append(f"### Requirement: {requirement} Verify {owner}\n\nThe benchmark SHALL verify {owner}.\n")
        mapping.append(f"  - id: {requirement}\n    criteria:")
        for index, check in enumerate((check for check in checks if check[3] == owner), 1):
            criterion = f"{requirement}-{index:02d}"
            criteria[check[1]] = (requirement, criterion)
            spec.append(f"#### Scenario: {criterion} Case {index}\n\n- **THEN** the case has its expected result\n")
            files = f"        files: [{owner}/code.go]\n" if check[0] == "go" else ""
            mapping.append(f"      - id: {criterion}\n{files}        tests: [{json.dumps(check[1])}]")
    directory = root / "openspec/specs/bench"
    directory.mkdir(parents=True)
    (directory / "spec.md").write_text("\n".join(spec), encoding="utf-8")
    (root / "mapping.yaml").write_text("\n".join(mapping) + "\n", encoding="utf-8")
    return checks, criteria


def configurations(checks):
    """The same checks, names, arguments and timeouts in both layouts."""
    python = json.dumps(Path(sys.executable).as_posix())
    # A different timeout keeps the last Go check out of the group of its package.
    apart = [check[1] for check in checks if check[0] == "go"][-1]
    settings = {"go": ("go-test-json", 120, "group_by_package"), "pytest": ("pytest", 120, "group_by_file"),
                "junit": ("junit-xml", 120, "group_by_command")}
    standalone, groups = [SETTINGS], {}
    counts = {}
    for index, (kind, selector, _, _) in enumerate(checks):
        result_format, timeout, option = settings[kind]
        prefix, case = selector.split("::")
        if selector == apart:
            timeout = 60
        shared, command = kind, ["go", "test", "-json", "-count=1", "-run", f"^{case}$", prefix]
        base = '["go"]'
        if kind == "pytest":
            base = f"[{python}]"
        elif kind == "junit":
            shared = "junit-" + prefix
            count = sum(check[1].startswith(prefix + "::") for check in checks)
            base = f'[{python}, "junit_report.py", "{{report_dir}}", "{prefix}", "{count}"]'
        text = json.dumps(command) if kind == "go" else base
        name = f"check-{index:04d}"
        standalone.append(f"[profiles.{name}]\nselector = {json.dumps(selector)}\ncommand = {text}\n"
                          f'result_format = "{result_format}"\ntimeout_seconds = {timeout}\n')
        header = (f"[reusable_profiles.{shared}]\ncommand = {base}\nresult_format = \"{result_format}\"\n"
                  f"timeout_seconds = 120\n{option} = true\n\n[reusable_profiles.{shared}.checks]")
        override = f", timeout_seconds = {timeout}" if timeout != 120 else ""
        groups.setdefault(header, []).append(f"{name} = {{ selector = {json.dumps(selector)}{override} }}")
        key = (shared, prefix if kind != "junit" else "", timeout)
        counts[key] = counts.get(key, 0) + 1
    grouped = [SETTINGS, *(header + "\n" + "\n".join(items) + "\n" for header, items in groups.items())]
    commands = sum(1 if key[0].startswith("junit") else -(-count // 64) for key, count in counts.items())
    return "\n".join(standalone), "\n".join(grouped), commands


def require(condition, message):
    if not condition:
        raise RuntimeError(message)


def exercise(project, checks, criteria, standalone, grouped, expected_commands):
    """Require the same outcomes and approval boundaries in both layouts."""
    expected = {(criteria[selector][1], selector): [outcome] for _, selector, outcome, _ in checks}
    base = project.use(standalone, "Standalone profiles")
    old = project.preview("--all")
    before = project.run("--all")
    require(project.results() == expected, "standalone profiles gave an unexpected result")

    project.use(grouped, "Grouped profiles")
    plan = project.preview("--all")
    fields = ("requirement", "criterion", "profile", "selector", "timeout_seconds")
    require([[check[f] for f in fields] for check in plan["checks"]] == [[check[f] for f in fields] for check in old["checks"]],
            "grouping changed the selected checks")
    separate = project.preview("--all", "--isolated")
    require(len({old["approval"], plan["approval"], separate["approval"]}) == 3, "approvals must not be interchangeable")
    for arguments, approval in ((["--all"], separate["approval"]), (["--all", "--isolated"], plan["approval"]), (["--all"], old["approval"])):
        require("BLOCKED" in project.vt("verify", *arguments, "--approve", approval, fails=True), "a foreign approval was accepted")
    after = project.run("--all")
    require(after["commands"] == expected_commands, f"expected {expected_commands} commands, ran {after['commands']}")
    require(project.results() == expected, "grouping changed a result")

    comparison = json.loads(project.vt("diff", "--base", base, "--format", "json"))
    require(len(comparison["checks"]) == len(checks) and all(c.get("base_evidence") and c.get("head_evidence") for c in comparison["checks"]),
            "a check lost its earlier evidence")
    states = {}
    for check in comparison["checks"]:
        states[check["state"]] = states.get(check["state"], 0) + 1
    require(not {"REGRESSION", "FIXED", "INCOMPARABLE", "NOT_RUN"} & set(states), f"unexpected comparison: {states}")

    isolated = project.run("--all", "--isolated")
    # Two records per check now: the group's and the isolated one agree.
    latest = project.results()
    require({key: set(value) for key, value in latest.items()} == {key: set(value) for key, value in expected.items()},
            "--isolated changed a result")

    selector = next(check[1] for check in checks if check[3] == "pkg01")
    requirement, criterion = criteria[selector]
    single = project.preview("--requirement", requirement, "--criterion", criterion)
    require(not single["checks"][0].get("group"), "a single check joined a group")
    project.vt("verify", "--requirement", requirement, "--criterion", criterion, "--approve", single["approval"])

    with (project.root / "pkg01/code.go").open("a", encoding="utf-8") as source:
        source.write("\n// Changed.\n")
    project.commit("Change one package")
    require("BLOCKED" in project.vt("verify", "--all", "--approve", plan["approval"], fails=True), "an approval outlived its commit")
    changed = project.run("--changed")
    owned = sum(check[3] == "pkg01" for check in checks)
    require(changed["checks"] == owned and changed["commands"] < owned, f"unexpected changed run: {changed}")
    return {"standalone": before, "grouped": after, "isolated": isolated, "changed": changed, "comparison": states}


def check_sample(project, result, expected, commands):
    require(result["checks"] == len(expected) and result["commands"] == commands,
            "measured workload changed")
    require(project.results() == expected, "measured outcomes changed")


def measure(project, layouts, repeat, expected=None, commands=None):
    """Time each layout with an empty and with a filled Go build cache."""
    rows = []
    with tempfile.TemporaryDirectory(prefix="vt-bench-cache-", ignore_cleanup_errors=True) as directory:
        warm = Path(directory) / "warm"
        project.env["GOCACHE"] = str(warm)
        subprocess.run(["go", "test", "-count=1", "-run", "^$", "./..."], cwd=project.root,
                       env=dict(project.env, CGO_ENABLED="0"), check=True, capture_output=True)
        for turn in range(repeat):
            for cache in ("cold", "warm"):
                for name, configuration in layouts.items():
                    target = Path(directory) / f"cold-{turn}-{name}" if cache == "cold" else warm
                    project.env["GOCACHE"] = str(target)
                    project.use(configuration, f"Measure {name}")
                    result = dict(project.run("--all"), layout=name, cache=cache)
                    if expected is not None:
                        check_sample(project, result, expected, commands if name == "grouped" else len(expected))
                    print(json.dumps(result), flush=True)
                    rows.append(result)
                    if cache == "cold":
                        shutil.rmtree(target, ignore_errors=True)
    summary = []
    for cache in ("cold", "warm"):
        for name in layouts:
            runs = [row for row in rows if (row["cache"], row["layout"]) == (cache, name)]
            memory = [row["peak_mib"] for row in runs if row["peak_mib"] is not None]
            summary.append({"cache": cache, "layout": name, "checks": runs[0]["checks"], "commands": runs[0]["commands"],
                            "samples_s": [row["seconds"] for row in runs],
                            "seconds": statistics.median(row["seconds"] for row in runs),
                            "range": [min(row["seconds"] for row in runs), max(row["seconds"] for row in runs)],
                            "peak_mib": max(memory) if memory else None, "runs": len(runs)})
    return summary


def go_only(configuration):
    """Drop the standalone profiles that do not run Go tests."""
    head, *blocks = re.split(r"\n(?=\[profiles\.)", configuration)
    kept = [block for block in blocks if 'result_format = "go-test-json"' in block]
    text = "\n".join([head, *kept])
    tomllib.loads(text)
    return text


def repository(vt, source, base, repeat, root):
    def show(revision, file="verification.toml"):
        for name in ("verification", "specs"):
            result = subprocess.run(["git", "show", f"{revision}:{name}/{file}"], cwd=source, capture_output=True, text=True, encoding="utf-8")
            if result.returncode == 0:
                return result.stdout.replace('"specs/', '"verification/')
        raise RuntimeError(f"{revision} has no self-verification {file}")

    archive = subprocess.run(["git", "archive", "--format=tar", "HEAD"], cwd=source, check=True, capture_output=True).stdout
    subprocess.run(["tar", "-xf", "-", "-C", str(root)], input=archive, check=True)
    # Newer tests have no standalone profile, so both layouts run the checks of the older revision.
    (root / "verification/test-mappings.yaml").write_text(show(base, "test-mappings.yaml"), encoding="utf-8")
    layouts = {"standalone": go_only(show(base)), "grouped": go_only(show("HEAD"))}
    project = Project(vt, root)
    (root / "veritrellis.toml").write_text(layouts["standalone"], encoding="utf-8")
    project.start()
    selected = {}
    for name, configuration in layouts.items():
        project.use(configuration, name)
        selected[name] = sorted((c["criterion"], c["selector"]) for c in project.preview("--all")["checks"])
    require(selected["standalone"] == selected["grouped"], "both configurations must select the same Go checks")
    return {"configuration_lines": {name: len(text.splitlines()) for name, text in layouts.items()},
            "measurements": measure(project, layouts, repeat)}


def main():
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("vt", nargs="?", default=shutil.which("vt"), help="built vt binary, by default the one on PATH")
    parser.add_argument("--quick", action="store_true", help="only require equivalent results")
    parser.add_argument("--packages", type=int, default=10)
    parser.add_argument("--tests", type=int, default=30, help="tests for each Go package, pytest file and JUnit suite")
    parser.add_argument("--repeat", type=int, default=3, help="measured runs of each layout and cache")
    parser.add_argument("--repository", metavar="REVISION", help="measure this repository against the configuration of REVISION")
    parser.add_argument("--output", type=Path)
    args = parser.parse_args()
    if args.packages < 2 or not 3 <= args.tests <= 99 or args.repeat < 1:
        parser.error("use at least 2 packages, 3 to 99 tests and 1 repetition")
    if not args.vt:
        parser.error("build vt first and give its path")
    vt = Path(args.vt).resolve(strict=True)
    report = {"platform": platform.platform(), "cpus": os.cpu_count(), "python": platform.python_version(),
              "go": subprocess.check_output(["go", "version"], text=True).strip()}
    with tempfile.TemporaryDirectory(prefix="vt-bench-", ignore_cleanup_errors=True) as directory:
        root = Path(directory).resolve() / "project"
        root.mkdir()
        if args.repository:
            source = Path(__file__).resolve().parents[1]
            report.update(repository(vt, source, args.repository, args.repeat, root))
        else:
            with_pytest = importlib.util.find_spec("pytest") is not None
            checks, criteria = fixture(root, args.packages, args.tests, with_pytest, not args.quick)
            standalone, grouped, commands = configurations(checks)
            project = Project(vt, root)
            (root / "veritrellis.toml").write_text(standalone, encoding="utf-8")
            project.start()
            report["runners"] = sorted({check[0] for check in checks})
            report["configuration_lines"] = {"standalone": len(standalone.splitlines()), "grouped": len(grouped.splitlines())}
            report["equivalence"] = exercise(project, checks, criteria, standalone, grouped, commands)
            if not args.quick:
                expected = {(criteria[s][1], s): [outcome] for _, s, outcome, _ in checks}
                report["measurements"] = measure(project, {"standalone": standalone, "grouped": grouped},
                                                 args.repeat, expected, commands)
    text = json.dumps(report, indent=2)
    if args.output:
        args.output.write_text(text + "\n", encoding="utf-8")
    print(text)


if __name__ == "__main__":
    main()
