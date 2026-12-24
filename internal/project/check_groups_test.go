package project

import (
	"archive/tar"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func pytestFixture(selector string) VerificationPlan {
	return VerificationPlan{groupable: true, Root: "repo", Revision: "head", Profile: selector, Selector: selector, Approval: selector,
		Command: []string{"python", "-B", "-c", pytestBridge, selector}, ResultFormat: "pytest", TimeoutSeconds: 30}
}

func junitFixture(selector string) VerificationPlan {
	return VerificationPlan{groupable: true, Root: "repo", Revision: "head", Profile: selector, Selector: selector, Approval: selector,
		Command: []string{"node", "--test", "{report_dir}/node.xml"}, ResultFormat: "junit-xml", TimeoutSeconds: 30}
}

func TestCaseGroupBoundaries(t *testing.T) {
	for _, runner := range []struct {
		name       string
		fixture    func(string) VerificationPlan
		one, other string
	}{
		{"pytest", pytestFixture, "tests/test_cart.py::test_total[one item]", "tests/test_cart.py::TestCart::test_total"},
		{"junit", junitFixture, "cart::adds", "checkout::pays"},
	} {
		for label, change := range map[string]func(*VerificationPlan){
			"revision":    func(p *VerificationPlan) { p.Revision = "base" },
			"executable":  func(p *VerificationPlan) { p.ExecutableHash = "changed" },
			"arguments":   func(p *VerificationPlan) { p.Command = append(p.Command, "-x") },
			"timeout":     func(p *VerificationPlan) { p.TimeoutSeconds++ },
			"environment": func(p *VerificationPlan) { p.environment = []string{"PATH=other"} },
			"docker":      func(p *VerificationPlan) { p.Docker = &DockerPlan{Image: "id"} },
			"custom":      func(p *VerificationPlan) { p.groupable = false },
		} {
			plans := []VerificationPlan{runner.fixture(runner.one), runner.fixture(runner.other)}
			change(&plans[1])
			GroupChecks(plans)
			if plans[0].group != nil || plans[1].group != nil {
				t.Errorf("%s: grouped incompatible %s", runner.name, label)
			}
		}
		plans := []VerificationPlan{runner.fixture(runner.one), runner.fixture(runner.other), runner.fixture(runner.one)}
		GroupChecks(plans)
		for _, p := range plans {
			if len(p.GroupSelectors()) != 2 || !slices.Contains(p.GroupSelectors(), p.Selector) || p.runKey() != plans[0].runKey() {
				t.Fatalf("%s: %+v", runner.name, p)
			}
		}
	}

	files := []VerificationPlan{pytestFixture("tests/a.py::test_one"), pytestFixture("tests/b.py::test_one")}
	GroupChecks(files)
	if files[0].group != nil {
		t.Error("grouped two pytest files")
	}
	mixed := []VerificationPlan{pytestFixture("tests/a.py::test_one"), junitFixture("tests/a.py::test_two")}
	GroupChecks(mixed)
	if mixed[0].group != nil {
		t.Error("grouped two runners")
	}

	plans := []VerificationPlan{pytestFixture("t.py::test_b[x y]"), pytestFixture("t.py::test_a")}
	GroupChecks(plans)
	if want := []string{"python", "-B", "-c", pytestGroupBridge, "t.py::test_a", "t.py::test_b[x y]"}; !slices.Equal(plans[0].Command, want) {
		t.Errorf("pytest command %q", plans[0].Command)
	}
	if shown := plans[0].DisplayCommand(); shown[3] != "<vt pytest adapter>" || len(shown) != 6 {
		t.Errorf("pytest preview %q", shown)
	}
	junit := []VerificationPlan{junitFixture("a::b"), junitFixture("a::c")}
	GroupChecks(junit)
	if !slices.Equal(junit[0].Command, junitFixture("a::b").Command) {
		t.Errorf("JUnit command %q", junit[0].Command)
	}

	many := func(fixture func(string) VerificationPlan, width, limit, maxBytes int) {
		t.Helper()
		var plans []VerificationPlan
		for i := range 300 {
			plans = append(plans, fixture(fmt.Sprintf("t.py::test_%s%d", strings.Repeat("x", width), i)))
		}
		GroupChecks(plans)
		for _, p := range plans {
			size := 0
			for _, selector := range p.GroupSelectors() {
				size += len(selector) + 1
			}
			if p.group == nil || len(p.GroupSelectors()) > limit || maxBytes > 0 && size > maxBytes+1 {
				t.Fatalf("%d cases and %d bytes", len(p.GroupSelectors()), size)
			}
		}
	}
	many(pytestFixture, 1, maxPytestCases, maxPytestBytes)
	many(pytestFixture, 1000, maxPytestCases, maxPytestBytes)
	many(junitFixture, 1, maxJUnitCases, 0)
	oversized := []VerificationPlan{pytestFixture("t.py::test_a"), pytestFixture("t.py::test_b[" + strings.Repeat("x", maxPytestBytes) + "]")}
	GroupChecks(oversized)
	if oversized[0].group != nil || oversized[1].group != nil {
		t.Error("grouped an oversized node")
	}

	for option, format := range map[string]string{"group_by_package": "go-test-json", "group_by_file": "pytest", "group_by_command": "junit-xml"} {
		for _, declared := range []string{"go-test-json", "pytest", "junit-xml"} {
			_, err := readProfileFixture(t, reusableLocal+fmt.Sprintf("[reusable_profiles.a]\ncommand=[\"tool\"]\nresult_format=%q\ntimeout_seconds=9\nmatch_prefix=\"tests/\"\n%s=true\n", declared, option))
			if (err == nil) != (declared == format) || err != nil && !strings.Contains(err.Error(), option+" requires "+format) {
				t.Errorf("%s with %s: %v", option, declared, err)
			}
		}
	}
}

// groupOutcomes returns the results of a shared process in selector order.
func groupResults(plans []VerificationPlan, result VerificationResult) string {
	var outcomes []string
	for _, plan := range plans {
		decided := result.forCheck(plan)
		outcomes = append(outcomes, ResultLabel(decided.Outcome, decided.FailureKind))
	}
	return strings.Join(outcomes, ", ")
}

func TestPytestGroup(t *testing.T) {
	python, err := exec.LookPath("python")
	if err != nil {
		t.Skip("Python is unavailable")
	}
	if err := exec.Command(python, "-B", "-m", "pytest", "--version").Run(); err != nil {
		t.Skip("pytest is unavailable in the selected Python environment")
	}
	const header = "import pytest\nfrom pathlib import Path\n"
	const shared = `
@pytest.fixture(scope="module")
def shared():
    yield 1
    raise RuntimeError("cleanup")
`
	// Retry a failed test once and report the first attempt as "rerun", as
	// pytest-rerunfailures does.
	const retry = `import pytest
from _pytest.runner import runtestprotocol
@pytest.hookimpl(tryfirst=True)
def pytest_runtest_protocol(item, nextitem):
    for last in (False, True):
        item._initrequest()
        reports = runtestprotocol(item, nextitem=nextitem, log=False)
        failed = any(report.failed for report in reports)
        for report in reports:
            if report.failed and not last:
                report.outcome = "rerun"
            item.ihook.pytest_runtest_logreport(report=report)
        if not failed:
            break
    return True
`
	for _, tt := range []struct {
		name, module string
		nodes        []string
		want         string
		conftest     string
	}{
		{name: "mixed results", module: `
@pytest.mark.parametrize("view", ["compact", "full view", "a::b"])
def test_view(view):
    assert view != "full view"
class TestCart:
    def test_total(self): pass
@pytest.mark.skip
def test_skipped(): pass
@pytest.mark.xfail
def test_known(): assert False
@pytest.fixture
def broken(): raise RuntimeError("fixture")
def test_setup(broken): pass
def test_unselected(): Path("unexpected-execution").touch()
`, nodes: []string{"test_view[compact]", "test_view[full view]", "test_view[a::b]", "TestCart::test_total", "test_skipped", "test_known", "test_setup", "test_missing", "test_view"},
			want: "PASSED, FAILED, PASSED, PASSED, SKIPPED, SKIPPED, ERROR, ERROR, ERROR"},
		{name: "all pass", module: "def test_a(): pass\ndef test_b(): pass\n", nodes: []string{"test_a", "test_b"}, want: "PASSED, PASSED"},
		{name: "fixture error beside a pass", module: "@pytest.fixture\ndef broken(): raise RuntimeError()\ndef test_a(broken): pass\ndef test_b(): pass\n",
			nodes: []string{"test_a", "test_b"}, want: "ERROR, PASSED"},
		{name: "cleanup of a shared fixture", module: shared + "def test_a(shared): pass\ndef test_b(shared): pass\ndef test_c(): assert False\n",
			nodes: []string{"test_a", "test_b", "test_c"}, want: "ERROR, ERROR, ERROR"},
		{name: "collection error", module: "def test_a(): pass\ndef test_b(): pass\nimport does_not_exist\n", nodes: []string{"test_a", "test_b"}, want: "ERROR, ERROR"},
		{name: "interruption", module: "def test_a(): pass\ndef test_b(): pytest.exit('stop')\n", nodes: []string{"test_a", "test_b"}, want: "ERROR, ERROR"},
		{name: "process killed", module: "import os\ndef test_a(): pass\ndef test_b(): os._exit(1)\n", nodes: []string{"test_a", "test_b"}, want: "ERROR, ERROR"},
		{name: "status without a failed test", module: "import atexit, os\ndef test_a(): pass\ndef test_b(): atexit.register(lambda: os._exit(1))\n",
			nodes: []string{"test_a", "test_b"}, want: "ERROR, ERROR"},
		// The next value of the fixture tears down the previous one in the setup of test_a[2].
		{name: "cleanup of a parameterized fixture", module: "@pytest.fixture(scope=\"module\", params=[1, 2])\ndef shared(request):\n    yield 1\n    assert request.param != 1\ndef test_a(shared): pass\ndef test_b(): pass\n",
			nodes: []string{"test_a[1]", "test_a[2]", "test_b"}, want: "ERROR, ERROR, ERROR"},
		{name: "cleanup of a parameterized fixture under xfail", module: "@pytest.fixture(scope=\"module\", params=[1, pytest.param(2, marks=pytest.mark.xfail)])\ndef shared(request):\n    yield 1\n    assert request.param != 1\ndef test_a(shared): pass\n",
			nodes: []string{"test_a[1]", "test_a[2]"}, want: "ERROR, SKIPPED"},
		{name: "cleanup error hidden by a retry", module: shared + "def test_a(shared): pass\ndef test_b(): pass\n",
			nodes: []string{"test_a", "test_b"}, want: "ERROR, ERROR", conftest: retry},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			if err := os.WriteFile(filepath.Join(root, "test_cart.py"), []byte(header+tt.module), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, "conftest.py"), []byte(tt.conftest), 0o600); err != nil {
				t.Fatal(err)
			}
			var plans []VerificationPlan
			for _, node := range tt.nodes {
				p := pytestFixture("test_cart.py::" + node)
				p.Root, p.Command[0], p.environment = root, python, verificationEnvironment()
				plans = append(plans, p)
			}
			GroupChecks(plans)
			result := runCommand(t.Context(), plans[0])
			if got := groupResults(plans, result); got != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
			if _, err := os.Stat(filepath.Join(root, "unexpected-execution")); !os.IsNotExist(err) {
				t.Error("an unselected test ran")
			}
		})
	}
}

func TestPytestGroupReports(t *testing.T) {
	const passed = `{"matched":1,"phases":{"setup":"passed","call":"passed","teardown":"passed"}}`
	const failed = `{"matched":1,"failed":true,"phases":{"setup":"passed","call":"failed","teardown":"passed"}}`
	const twice = `{"matched":2,"phases":{}}`
	const repeated = `{"matched":1,"duplicate":true,"phases":{"setup":"passed","call":"passed","teardown":"passed"}}`
	const maskedCleanup = `{"matched":1,"expected_failure":true,"phases":{"setup":"passed","call":"skipped","teardown":"skipped"}}`
	report := func(exit int, a, b string) string {
		return fmt.Sprintf(`{"exit_code":%d,"cases":{"t.py::a":%s,"t.py::b":%s}}`, exit, a, b)
	}
	for _, tt := range []struct {
		name, data string
		exit       int
		want       string
	}{
		{"mixed", report(1, passed, failed), 1, "PASSED, FAILED"},
		{"duplicate node", report(0, passed, twice), 0, "PASSED, ERROR"},
		{"shared cleanup error under xfail", report(0, passed, maskedCleanup), 0, "ERROR, ERROR"},
		{"repeated phase", report(0, passed, repeated), 0, "PASSED, ERROR"},
		{"absent", "", 0, "ERROR, ERROR"},
		{"truncated", report(0, passed, passed)[:60], 0, "ERROR, ERROR"},
		{"another selection", `{"exit_code":0,"cases":{"t.py::a":` + passed + `,"t.py::c":` + passed + `}}`, 0, "ERROR, ERROR"},
		{"extra node", `{"exit_code":0,"cases":{"t.py::a":` + passed + `,"t.py::b":` + passed + `,"t.py::c":` + passed + `}}`, 0, "ERROR, ERROR"},
		{"other exit", report(0, passed, passed), 1, "ERROR, ERROR"},
		{"failure with exit zero", report(0, passed, failed), 0, "ERROR, ERROR"},
		{"unexplained exit", report(1, passed, passed), 1, "ERROR, ERROR"},
		{"internal error", report(3, passed, failed), 3, "ERROR, ERROR"},
	} {
		plans := []VerificationPlan{pytestFixture("t.py::a"), pytestFixture("t.py::b")}
		GroupChecks(plans)
		result := VerificationResult{Outcome: "PASSED", ExitCode: &tt.exit}
		result.readPytestReport(plans[0], []byte(tt.data))
		if got := groupResults(plans, result); got != tt.want {
			t.Errorf("%s: got %s, want %s", tt.name, got, tt.want)
		}
	}
}

func junitGroup(selectors []string, reports []reportFile, exit int) string {
	var plans []VerificationPlan
	for _, selector := range selectors {
		plans = append(plans, junitFixture(selector))
	}
	GroupChecks(plans)
	result := VerificationResult{Outcome: "PASSED", ExitCode: &exit}
	result.readJUnitReports(plans[0], reports)
	return groupResults(plans, result)
}

func TestJUnitGroup(t *testing.T) {
	for _, tt := range []struct {
		fixture   string
		selectors []string
		exit      int
		want      string
	}{
		{"pytest.xml", []string{"test_a::test_ok", "test_a::test_p[b]", "test_a::test_fail", "test_a::test_err", "test_a::test_skip", "test_a::test_missing"}, 1,
			"PASSED, PASSED, FAILED (failure), FAILED (error), SKIPPED, ERROR"},
		{"surefire.xml", []string{"demo.DemoTest::ok", "demo.DemoTest::fail", "demo.DemoTest::boom", "demo.DemoTest::skip"}, 1,
			"PASSED, FAILED (failure), FAILED (error), SKIPPED"},
		{"phpunit.xml", []string{"App.Tests.CartTest::testTotal", "App.Tests.CartTest::testFail", "App.Tests.CartTest::testBoom"}, 2, "PASSED, FAILED (failure), FAILED (error)"},
		{"surefire-rerun.xml", []string{"demo.RetryTest::flaky", "demo.RetryTest::broken"}, 1, "ERROR, FAILED (failure)"},
		// A failed case that no check selected may be an error of the whole run.
		{"vitest.xml", []string{"v.test.mjs::suite > ok", "v.test.mjs::suite > skip"}, 1, "ERROR, SKIPPED"},
		{"vitest.xml", []string{"v.test.mjs::suite > ok", "v.test.mjs::suite > skip"}, 0, "ERROR, ERROR"},
	} {
		if got := junitGroup(tt.selectors, readJUnitFixture(t, tt.fixture), tt.exit); got != tt.want {
			t.Errorf("%s exit %d: got %s, want %s", tt.fixture, tt.exit, got, tt.want)
		}
	}
	suite := func(cases string) []reportFile {
		return []reportFile{{"r.xml", []byte("<testsuite>" + cases + "</testsuite>")}}
	}
	const a, b = `<testcase classname="t" name="a"/>`, `<testcase classname="t" name="b"/>`
	for _, tt := range []struct {
		name    string
		reports []reportFile
		exit    int
		want    string
	}{
		{"no report", nil, 0, "ERROR, ERROR"},
		{"duplicate case", suite(a + b + b), 0, "PASSED, ERROR"},
		{"duplicate across files", append(suite(a+b), suite(a)...), 0, "ERROR, PASSED"},
		{"unexplained exit", suite(a + b), 1, "ERROR, ERROR"},
		{"unhandled error reported by Vitest", suite(a + b + `<testcase classname="vitest unhandled errors" name="Uncaught Exception: late"><error/></testcase>`), 1, "ERROR, ERROR"},
		{"suite hook beside a failed case", suite(a + `<testcase classname="t" name="b"><failure/></testcase><testcase classname="t" name="suite"><failure/></testcase>`), 1, "ERROR, FAILED (failure)"},
		{"truncated report", []reportFile{{"r.xml", []byte("<testsuite>" + a + b)}}, 0, "ERROR, ERROR"},
		{"one unsafe file", append(suite(a+b), reportFile{"x.xml", []byte("<!DOCTYPE x>")}), 0, "ERROR, ERROR"},
		{"conflicting case", suite(a + `<testcase classname="t" name="b"><failure/><skipped/></testcase>`), 1, "PASSED, ERROR"},
	} {
		if got := junitGroup([]string{"t::a", "t::b"}, tt.reports, tt.exit); got != tt.want {
			t.Errorf("%s: got %s, want %s", tt.name, got, tt.want)
		}
	}
}

// TestDockerCaseGroup reads what a container of a grouped check sends back.
func TestDockerCaseGroup(t *testing.T) {
	docker := &DockerPlan{Executable: "docker", Host: "local", Image: "pinned", Flags: []string{"--network=none"}}
	plans := []VerificationPlan{junitFixture("t::a"), junitFixture("t::b")}
	for i := range plans {
		plans[i].Docker = docker
	}
	GroupChecks(plans)
	if plans[0].group == nil || !slices.Contains(dockerCommand(plans[0]), junitDockerReportDir+"/node.xml") || !slices.Contains(plans[1].DisplayCommand(), "--network=none") {
		t.Fatalf("container command %q", dockerCommand(plans[0]))
	}
	var archive bytes.Buffer
	writer := tar.NewWriter(&archive)
	data := `<testsuite><testcase classname="t" name="a"/><testcase classname="t" name="b"><failure/></testcase></testsuite>`
	if err := writer.WriteHeader(&tar.Header{Name: "./r.xml", Typeflag: tar.TypeReg, Mode: 0o600, Size: int64(len(data))}); err != nil {
		t.Fatal(err)
	}
	writer.Write([]byte(data))
	writer.Close()
	reports, err := reportKinds["junit-xml"].readArchive(archive.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	exit := 1
	result := VerificationResult{Outcome: "FAILED", ExitCode: &exit}
	result.readJUnitReports(plans[0], reports)
	if got := groupResults(plans, result); got != "PASSED, FAILED (failure)" {
		t.Error(got)
	}

	nodes := []VerificationPlan{pytestFixture("t.py::a"), pytestFixture("t.py::b")}
	for i := range nodes {
		nodes[i].Docker = docker
	}
	GroupChecks(nodes)
	shown := nodes[0].DisplayCommand()
	if !slices.Contains(shown, "<vt pytest adapter>") || !slices.Equal(shown[len(shown)-2:], []string{"t.py::a", "t.py::b"}) {
		t.Errorf("container preview %q", shown)
	}
	if encoded, err := json.Marshal(nodes[0]); err != nil || bytes.Contains(encoded, []byte("groupable")) {
		t.Errorf("plan %s: %v", encoded, err)
	}
}
