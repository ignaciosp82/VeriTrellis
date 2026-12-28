package project

import (
	"archive/tar"
	"bytes"
	"context"
	"database/sql"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func readJUnitFixture(t *testing.T, name string) []reportFile {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "junit", name))
	if err != nil {
		t.Fatal(err)
	}
	return []reportFile{{name, data}}
}

// TestJUnitOutcomes normalizes reports captured from pytest, Node, Vitest,
// Jest, gotestsum, Maven Surefire, Gradle, PHPUnit, .NET (xUnit with
// JunitXml.TestLogger), Minitest, RSpec, Mocha, Playwright, Bun, GoogleTest
// and CTest, plus the documented Surefire rerun shape. FAILED cases
// also name the element that failed them; pytest, Surefire and PHPUnit report
// both failure and error elements.
func TestJUnitOutcomes(t *testing.T) {
	for _, tt := range []struct {
		fixture, selector string
		exit              int
		want              string
	}{
		{"pytest.xml", "test_a::test_ok", 0, "PASSED"},
		{"pytest.xml", "test_a::test_p[b]", 0, "PASSED"},
		{"pytest.xml", "test_a.TestK::test_m", 0, "PASSED"},
		{"pytest.xml", "test_a::test_fail", 1, "FAILED (failure)"},
		{"pytest.xml", "test_a::test_err", 1, "FAILED (error)"},
		{"pytest.xml", "test_a::test_skip", 0, "SKIPPED"},
		{"pytest.xml", "test_a::test_missing", 0, "ERROR"},
		{"pytest.xml", "test_a::test_ok", 1, "ERROR"},
		{"pytest.xml", "test_a::test_fail", 0, "ERROR"},
		{"pytest.xml", "test_a::test_skip", 1, "ERROR"},
		{"node.xml", "test::ok", 0, "PASSED"},
		{"node.xml", "test::nested ok", 0, "PASSED"},
		{"node.xml", "test::fail", 1, "FAILED (failure)"},
		{"node.xml", "test::skip", 0, "SKIPPED"},
		{"node24.xml", "test::ok", 0, "PASSED"},
		{"node24.xml", "suite::nested ok", 0, "PASSED"},
		{"node24.xml", "test::fail", 1, "FAILED (failure)"},
		{"vitest.xml", "v.test.mjs::suite > ok", 0, "PASSED"},
		{"vitest.xml", "v.test.mjs::suite > fail", 1, "FAILED (failure)"},
		{"vitest.xml", "v.test.mjs::suite > skip", 0, "SKIPPED"},
		{"jest.xml", "suite ok::suite ok", 0, "PASSED"},
		{"jest.xml", "top::top", 0, "PASSED"},
		{"jest.xml", "suite fail::suite fail", 1, "FAILED (failure)"},
		{"gotestsum.xml", "example.com/demo::TestOK", 0, "PASSED"},
		{"gotestsum.xml", "example.com/demo::TestSub/case_one", 0, "PASSED"},
		{"gotestsum.xml", "example.com/demo::TestFail", 1, "FAILED (failure)"},
		{"gotestsum.xml", "example.com/demo::TestSkip", 0, "SKIPPED"},
		{"surefire.xml", "demo.DemoTest::ok", 0, "PASSED"},
		{"surefire.xml", "demo.DemoTest::fail", 1, "FAILED (failure)"},
		{"surefire.xml", "demo.DemoTest::boom", 1, "FAILED (error)"},
		{"surefire.xml", "demo.DemoTest::skip", 0, "SKIPPED"},
		{"gradle.xml", "demo.DemoTest::ok()", 0, "PASSED"},
		{"surefire-rerun.xml", "demo.RetryTest::flaky", 0, "ERROR"},
		{"surefire-rerun.xml", "demo.RetryTest::broken", 1, "FAILED (failure)"},
		{"phpunit.xml", "App.Tests.CartTest::testTotal", 0, "PASSED"},
		{"phpunit.xml", "App.Tests.CartTest::testRate with data set #1", 0, "PASSED"},
		{"phpunit.xml", "App.Tests.CartTest::testFail", 1, "FAILED (failure)"},
		{"phpunit.xml", "App.Tests.CartTest::testBoom", 2, "FAILED (error)"},
		{"phpunit.xml", "App.Tests.CartTest::testSkip", 0, "SKIPPED"},
		{"dotnet.xml", "App.Tests.CartTests::Total", 0, "PASSED"},
		{"dotnet.xml", "App.Tests.CartTests::Rate(r: 20)", 0, "PASSED"},
		{"dotnet.xml", "App.Tests.CartTests::Fail", 1, "FAILED (failure)"},
		{"dotnet.xml", "App.Tests.CartTests::Boom", 1, "FAILED (failure)"},
		{"dotnet.xml", "App.Tests.CartTests::Skip", 0, "SKIPPED"},
		{"minitest.xml", "CartTest::test_pass", 0, "PASSED"},
		{"minitest.xml", "CartTest::test_fail", 1, "FAILED (failure)"},
		{"minitest.xml", "CartTest::test_err", 1, "FAILED (error)"},
		{"minitest.xml", "CartTest::test_skip", 0, "SKIPPED"},
		{"rspec.xml", "a_spec::cart pass", 0, "PASSED"},
		{"rspec.xml", "a_spec::cart fail", 1, "FAILED (failure)"},
		{"rspec.xml", "a_spec::cart pend", 0, "SKIPPED"},
		{"rspec.xml", "a_spec::cart dup", 0, "ERROR"},
		{"mocha.xml", "s::flaky", 1, "ERROR"},
		{"mocha.xml", "s::fail", 1, "FAILED (failure)"},
		{"mocha.xml", "s::pending", 0, "SKIPPED"},
		{"playwright.xml", "p/a.spec.js::s › pass", 0, "PASSED"},
		{"playwright.xml", "p/a.spec.js::s › fail", 1, "FAILED (error)"},
		{"playwright.xml", "p/a.spec.js::s › fixme", 0, "SKIPPED"},
		{"bun.xml", "s::pass", 0, "PASSED"},
		{"bun.xml", "s::todo", 0, "SKIPPED"},
		{"bun.xml", "s::flaky", 0, "ERROR"},
		{"gtest.xml", "S::Pass", 0, "PASSED"},
		{"gtest.xml", "S::Skip", 0, "SKIPPED"},
		// GoogleTest and CTest mark disabled tests only with an attribute.
		{"gtest.xml", "S::DISABLED_Off", 0, "SKIPPED"},
		{"ctest.xml", "all::all", 0, "PASSED"},
		{"ctest.xml", "off::off", 0, "SKIPPED"},
		{"ctest.xml", "skipped::skipped", 0, "SKIPPED"},
		// jest-junit writes a todo like a pass that took no time.
		{"jest-todo.xml", "s pass::s pass", 0, "PASSED"},
		{"jest-todo.xml", "s todo::s todo", 0, "ERROR"},
		{"jest-todo.xml", "s skip::s skip", 0, "SKIPPED"},
		{"jest-todo.xml", "s fail::s fail", 1, "FAILED (failure)"},
	} {
		if got := ResultLabel(junitOutcome(readJUnitFixture(t, tt.fixture), tt.selector, tt.exit)); got != tt.want {
			t.Errorf("%s %s exit %d: got %s, want %s", tt.fixture, tt.selector, tt.exit, got, tt.want)
		}
	}
}

func TestJUnitRejectsAmbiguousAndUnsafeReports(t *testing.T) {
	valid := `<testsuite><testcase classname="a" name="b"/></testsuite>`
	for name, reports := range map[string][]reportFile{
		"no report":         nil,
		"duplicate file":    {{"one.xml", []byte(valid)}, {"two.xml", []byte(valid)}},
		"duplicate case":    {{"r.xml", []byte(`<testsuites><testsuite><testcase classname="a" name="b"/></testsuite><testsuite><testcase classname="a" name="b"/></testsuite></testsuites>`)}},
		"ambiguous split":   {{"r.xml", []byte(`<testsuite><testcase classname="a::b" name="c"/><testcase classname="a" name="b::c"/></testsuite>`)}},
		"doctype":           {{"r.xml", []byte(`<!DOCTYPE testsuite [<!ENTITY x "y">]><testsuite><testcase classname="a" name="b"/></testsuite>`)}},
		"malformed":         {{"r.xml", []byte(`<testsuite><testcase classname="a" name="b">`)}},
		"other root":        {{"r.xml", []byte(`<results><testcase classname="a" name="b"/></results>`)}},
		"empty file":        {{"r.xml", nil}},
		"conflicting":       {{"r.xml", []byte(`<testsuite><testcase classname="a" name="b"><failure/><skipped/></testcase></testsuite>`)}},
		"unsupported codec": {{"r.xml", []byte(`<?xml version="1.0" encoding="ISO-8859-1"?><testsuite><testcase classname="a" name="b"/></testsuite>`)}},
	} {
		selector := "a::b"
		if name == "ambiguous split" {
			selector = "a::b::c"
		}
		if got, _ := junitOutcome(reports, selector, 1); name == "conflicting" && got != "ERROR" {
			t.Errorf("%s: got %s, want ERROR", name, got)
		}
		if got, kind := junitOutcome(reports, selector, 0); got != "ERROR" || kind != "" {
			t.Errorf("%s: got %s, want ERROR", name, got)
		}
	}
	// A nested element with the same name is not a case outcome.
	nested := []reportFile{{"r.xml", []byte(`<testsuite><testcase classname="a" name="b"><system-out><failure/></system-out></testcase></testsuite>`)}}
	if got, _ := junitOutcome(nested, "a::b", 0); got != "PASSED" {
		t.Errorf("nested element: got %s, want PASSED", got)
	}
}

func TestJUnitReportDirectory(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("a.xml", `<testsuite><testcase classname="a" name="b"/></testsuite>`)
	write("notes.txt", "ignored")
	reports, err := reportKinds["junit-xml"].readDirectory(dir)
	if err != nil || len(reports) != 1 || ResultLabel(junitOutcome(reports, "a::b", 0)) != "PASSED" {
		t.Fatalf("reports %v, err %v", reports, err)
	}
	write("big.xml", strings.Repeat(" ", junitReportLimit))
	if _, err := reportKinds["junit-xml"].readDirectory(dir); err == nil {
		t.Fatal("oversized reports were accepted")
	}
	os.Remove(filepath.Join(dir, "big.xml"))
	if runtime.GOOS != "windows" {
		if err := os.Symlink(filepath.Join(dir, "a.xml"), filepath.Join(dir, "link.xml")); err != nil {
			t.Fatal(err)
		}
		if _, err := reportKinds["junit-xml"].readDirectory(dir); err == nil {
			t.Fatal("a symbolic link was accepted as a report")
		}
	}
}

func TestJUnitReportArchive(t *testing.T) {
	var buffer bytes.Buffer
	writer := tar.NewWriter(&buffer)
	add := func(header *tar.Header, content string) {
		header.Size = int64(len(content))
		if err := writer.WriteHeader(header); err != nil {
			t.Fatal(err)
		}
		if _, err := writer.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	add(&tar.Header{Name: "./", Typeflag: tar.TypeDir, Mode: 0o755}, "")
	add(&tar.Header{Name: "./r.xml", Typeflag: tar.TypeReg, Mode: 0o644}, `<testsuite><testcase classname="a" name="b"/></testsuite>`)
	add(&tar.Header{Name: "./sub/other.xml", Typeflag: tar.TypeReg, Mode: 0o644}, `<testsuite><testcase classname="a" name="b"/></testsuite>`)
	writer.Close()
	reports, err := reportKinds["junit-xml"].readArchive(buffer.Bytes())
	if err != nil || len(reports) != 1 || ResultLabel(junitOutcome(reports, "a::b", 0)) != "PASSED" {
		t.Fatalf("reports %v, err %v", reports, err)
	}
	buffer.Reset()
	writer = tar.NewWriter(&buffer)
	add(&tar.Header{Name: "./r.xml", Typeflag: tar.TypeSymlink, Linkname: "/etc/passwd"}, "")
	writer.Close()
	if _, err := reportKinds["junit-xml"].readArchive(buffer.Bytes()); err == nil {
		t.Fatal("a symbolic link was accepted from the archive")
	}
}

func TestJUnitProfileValidation(t *testing.T) {
	for _, selector := range []string{"", "TestOnly", "pkg::", "a::b"} {
		err := validateJUnitProfile(verificationProfile{Selector: selector})
		if (err == nil) != (selector == "a::b") {
			t.Errorf("selector %q: err %v", selector, err)
		}
	}
	got := reportCommand([]string{"pytest", "--junitxml={report_dir}/r.xml", "-q"}, "/tmp/x")
	if strings.Join(got, " ") != "pytest --junitxml=/tmp/x/r.xml -q" {
		t.Fatalf("command %v", got)
	}
}

// TestJUnitRunner runs pytest through the junit-xml result format, writing the
// report to the directory vt provides for the execution.
func TestJUnitRunner(t *testing.T) {
	python, err := exec.LookPath("python")
	if err != nil {
		t.Skip("Python is unavailable")
	}
	if err := exec.Command(python, "-B", "-m", "pytest", "--version").Run(); err != nil {
		t.Skip("pytest is unavailable in the selected Python environment")
	}
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "test_cart.py"), []byte(`import pytest

def test_total():
    pass

def test_discount():
    assert 1 == 2

@pytest.mark.skip(reason="pending")
def test_coupon():
    pass
`), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct{ node, selector, want string }{
		{"test_cart.py::test_total", "test_cart::test_total", "PASSED"},
		{"test_cart.py::test_discount", "test_cart::test_discount", "FAILED"},
		{"test_cart.py::test_coupon", "test_cart::test_coupon", "SKIPPED"},
		{"test_cart.py::test_total", "test_cart::test_other", "ERROR"},
	} {
		plan := VerificationPlan{
			Root: root, Selector: tt.selector, ResultFormat: "junit-xml", TimeoutSeconds: 60,
			Command:     []string{python, "-B", "-m", "pytest", "-q", "-p", "no:cacheprovider", "--junitxml={report_dir}/pytest.xml", tt.node},
			environment: verificationEnvironment(),
		}
		if got := runCommand(context.Background(), plan); got.Outcome != tt.want {
			t.Errorf("%s: got %s, want %s", tt.node, got.Outcome, tt.want)
		}
	}
	// A run that writes no report gets no credit.
	plan := VerificationPlan{
		Root: root, Selector: "test_cart::test_total", ResultFormat: "junit-xml", TimeoutSeconds: 60,
		Command:     []string{python, "-B", "-m", "pytest", "-q", "-p", "no:cacheprovider", "test_cart.py::test_total"},
		environment: verificationEnvironment(),
	}
	if got := runCommand(context.Background(), plan); got.Outcome != "ERROR" {
		t.Errorf("missing report: got %s, want ERROR", got.Outcome)
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 1 {
		t.Fatalf("the run left files in the project: %v %v", entries, err)
	}
}

// TestJUnitDockerBootstrap runs the container bootstrap with /bin/sh on the
// host, using temporary directories in place of /work and the report path.
func TestJUnitDockerBootstrap(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the bootstrap runs in a Linux container")
	}
	work, reports := t.TempDir(), filepath.Join(t.TempDir(), "vt-junit")
	bootstrap := strings.NewReplacer("/work", work, junitDockerReportDir, reports).Replace(reportKinds["junit-xml"].dockerBootstrap())
	var snapshot bytes.Buffer
	writer := tar.NewWriter(&snapshot)
	script := `echo "noise on stdout"; printf '<testsuite><testcase classname="a" name="b"><failure/></testcase></testsuite>' > "$1/r.xml"; exit 3`
	if err := writer.WriteHeader(&tar.Header{Name: "check.sh", Mode: 0o755, Size: int64(len(script))}); err != nil {
		t.Fatal(err)
	}
	writer.Write([]byte(script))
	writer.Close()
	cmd := exec.Command("/bin/sh", "-c", bootstrap, "vt-test", "/bin/sh", filepath.Join(work, "check.sh"), reports)
	cmd.Stdin = &snapshot
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	err := cmd.Run()
	exit, ok := err.(*exec.ExitError)
	if !ok || exit.ExitCode() != 3 {
		t.Fatalf("exit status: %v", err)
	}
	parsed, err := reportKinds["junit-xml"].readArchive(stdout.Bytes())
	if err != nil || ResultLabel(junitOutcome(parsed, "a::b", 3)) != "FAILED (failure)" {
		t.Fatalf("reports %v, err %v", parsed, err)
	}
}

// TestFailureKindMigration upgrades evidence recorded before schema 8: it
// keeps its result and reads without a failure kind, while new evidence
// stores only the JUnit element names.
func TestFailureKindMigration(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err = migrate(ctx, conn, "demo"); err != nil {
		t.Fatal(err)
	}
	if _, err = conn.ExecContext(ctx, `
	ALTER TABLE verification_evidence DROP COLUMN mutation_json; `+dropHistorySchema+` DROP TABLE agent_request;
	ALTER TABLE verification_evidence DROP COLUMN scan_json;
	ALTER TABLE verification_evidence DROP COLUMN failure_kind;
	PRAGMA user_version=7;
	INSERT INTO verification_evidence(criterion_id,revision,selector,profile,plan_hash,environment_hash,command_json,result,duration_ms,evidence_uid)
	VALUES(1,'old','a::b','junit','plan','env','[]','FAILED',1,'old')`); err != nil {
		t.Fatal(err)
	}
	read := func(version int) []HistoricalEvidence {
		t.Helper()
		rows := []CriterionDetails{{rowID: 1}}
		if err := readEvidence(ctx, conn, []*CriterionDetails{&rows[0]}, version); err != nil {
			t.Fatal(err)
		}
		return rows[0].Evidence
	}
	if e := read(7); len(e) != 1 || e[0].Result != "FAILED" || e[0].FailureKind != "" {
		t.Fatalf("schema 7: %+v", e)
	}
	if err = migrate(ctx, conn, "demo"); err != nil {
		t.Fatal(err)
	}
	if version, err := databaseVersion(ctx, conn, false); err != nil || version != schemaVersion {
		t.Fatalf("version %d, err %v", version, err)
	}
	insert := func(kind string) error {
		_, err := conn.ExecContext(ctx, `
		INSERT INTO verification_evidence(criterion_id,revision,selector,profile,plan_hash,environment_hash,command_json,result,duration_ms,failure_kind,evidence_uid)
		VALUES(1,'new','a::b','junit','plan','env','[]','FAILED',1,?,lower(hex(randomblob(16))))`, kind)
		return err
	}
	if err := insert("error"); err != nil {
		t.Fatal(err)
	}
	if insert("crash") == nil {
		t.Fatal("an unknown failure kind was stored")
	}
	e := read(schemaVersion)
	if len(e) != 2 || ResultLabel(e[0].Result, e[0].FailureKind) != "FAILED (error)" || ResultLabel(e[1].Result, e[1].FailureKind) != "FAILED" {
		t.Fatalf("schema 8: %+v", e)
	}
	for _, tt := range []struct {
		result, kind string
		valid        bool
	}{{"FAILED", "failure", true}, {"FAILED", "error", true}, {"PASSED", "", true}, {"PASSED", "error", false}, {"FAILED", "crash", false}} {
		if validFailureKind(tt.result, tt.kind) != tt.valid {
			t.Errorf("%s %q: want valid=%v", tt.result, tt.kind, tt.valid)
		}
	}
}
