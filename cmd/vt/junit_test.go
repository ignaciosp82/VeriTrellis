package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"veritrellis/internal/project"
)

// TestJUnitExample verifies the JUnit XML example with Node's built-in test
// runner, then records a regression after the coupon calculation breaks.
func TestJUnitExample(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("Node.js is unavailable")
	}
	if output, err := exec.Command("node", "--test-reporter=junit", "--version").CombinedOutput(); err != nil {
		t.Skipf("this Node.js has no JUnit reporter: %s", output)
	}
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(filepath.Join("..", "..", "examples", "junit-xml"))); err != nil {
		t.Fatal(err)
	}
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=VeriTrellis", "-c", "user.email=vt@example.test", "-c", "commit.gpgsign=false"}, args...)...)
		cmd.Dir = root
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, output)
		}
	}
	vt := func(args ...string) (string, error) {
		t.Helper()
		var output bytes.Buffer
		err := run(context.Background(), args, func() (string, error) { return root, nil }, &output)
		return output.String(), err
	}
	verify := func(criterion, profile string) string {
		t.Helper()
		selection := []string{"verify", "--requirement", "CART-001", "--criterion", criterion, "--profile", profile}
		plan, err := vt(append(selection, "--dry-run")...)
		_, approval, found := strings.Cut(plan, "Approval: ")
		if err != nil || !found || !strings.Contains(plan, "Result format: junit-xml") || !strings.Contains(plan, "{report_dir}") {
			t.Fatalf("unexpected plan: %v\n%s", err, plan)
		}
		output, _ := vt(append(selection, "--approve", strings.TrimSpace(approval))...)
		return output
	}
	git("init", "--quiet")
	git("config", "--local", "core.autocrlf", "false")
	git("add", ".")
	git("commit", "-qm", "Example")
	for _, args := range [][]string{{"init"}, {"requirements", "import", "--apply"}} {
		if output, err := vt(args...); err != nil {
			t.Fatalf("vt %v: %v\n%s", args, err, output)
		}
	}
	for _, check := range [][2]string{{"CART-001-01", "cart-total"}, {"CART-001-02", "cart-coupon"}} {
		if output := verify(check[0], check[1]); !strings.Contains(output, "Result: PASSED") {
			t.Fatalf("%s: %s\n%s", check[0], output, nodeReport(t, root))
		}
	}
	cart := filepath.Join(root, "cart.mjs")
	data, err := os.ReadFile(cart)
	if err != nil {
		t.Fatal(err)
	}
	broken := strings.Replace(string(data), "amount - (amount * percent) / 100", "amount - percent", 1)
	if broken == string(data) {
		t.Fatal("the example changed; update the regression edit")
	}
	if err := os.WriteFile(cart, []byte(broken), 0o600); err != nil {
		t.Fatal(err)
	}
	git("commit", "-qam", "Break coupons")
	if output := verify("CART-001-02", "cart-coupon"); !strings.Contains(output, "Result: FAILED") {
		t.Fatalf("expected a failed coupon check: %s\n%s", output, nodeReport(t, root))
	}
	if output := verify("CART-001-01", "cart-total"); !strings.Contains(output, "Result: PASSED") {
		t.Fatalf("expected the unaffected check to pass: %s\n%s", output, nodeReport(t, root))
	}
}

// nodeReport reruns the example's tests outside vt to explain a failure.
func nodeReport(t *testing.T, root string) string {
	t.Helper()
	version, _ := exec.Command("node", "--version").CombinedOutput()
	report := filepath.Join(t.TempDir(), "node.xml")
	cmd := exec.Command("node", "--test", "--test-reporter=junit", "--test-reporter-destination="+report, "cart.test.mjs")
	cmd.Dir = root
	output, err := cmd.CombinedOutput()
	data, _ := os.ReadFile(report)
	return fmt.Sprintf("node %s exit: %v\noutput: %s\nreport:\n%s", strings.TrimSpace(string(version)), err, output, data)
}

// TestJUnitFailureKind records a JUnit failure and a JUnit error as FAILED
// evidence and shows which element failed each case in every report format.
func TestJUnitFailureKind(t *testing.T) {
	root := t.TempDir()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	write := func(name, content string) {
		t.Helper()
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	vtIn := func(dir string, args ...string) string {
		t.Helper()
		var output bytes.Buffer
		if err := run(context.Background(), args, func() (string, error) { return dir, nil }, &output); err != nil &&
			args[0] != "verify" {
			t.Fatalf("vt %v: %v\n%s", args, err, output.String())
		}
		return output.String()
	}
	vt := func(args ...string) string { t.Helper(); return vtIn(root, args...) }
	keys := t.TempDir()
	_, public, _ := strings.Cut(vtIn(keys, "evidence", "keygen", "--output", "ci.key"), "signer = ")
	private, err := os.ReadFile(filepath.Join(keys, "ci.key"))
	if err != nil {
		t.Fatal(err)
	}
	write("openspec/specs/cart/spec.md", "## Requirements\n\n### Requirement: CART-001 Cart\n\n#### Scenario: CART-001-01 Asserts\n\n#### Scenario: CART-001-02 Crashes\n")
	write("mapping.yaml", "requirements:\n  - id: CART-001\n    criteria:\n      - id: CART-001-01\n        tests: [\"demo::asserts\"]\n      - id: CART-001-02\n        tests: [\"demo::crashes\"]\n")
	profile := func(name, element string) string {
		return fmt.Sprintf(`
[profiles.%s]
selector = "demo::%s"
command = [%q, "-test.run=^TestJUnitReportSubprocess$", "--", %q, "{report_dir}"]
result_format = "junit-xml"
timeout_seconds = 30
`, name, name, filepath.ToSlash(executable), element)
	}
	write("veritrellis.toml", fmt.Sprintf("[project]\nname = \"cart\"\nid = %q\n\n[paths]\nmappings = [\"mapping.yaml\"]\n\n"+
		"[security]\nexecution_mode = \"local\"\nallow_network = true\n\n[evidence.trust.keys]\nci = %s\n", portabilityProjectID, strings.TrimSpace(public))+
		profile("asserts", "failure")+profile("crashes", "error"))
	for _, args := range [][]string{
		{"init", "--quiet"}, {"config", "--local", "core.autocrlf", "false"}, {"add", "."},
		{"-c", "user.name=VeriTrellis", "-c", "user.email=vt@example.test", "-c", "commit.gpgsign=false", "commit", "-qm", "Fixture"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, output)
		}
	}
	vt("init")
	vt("requirements", "import", "--apply")
	for _, check := range [][3]string{{"CART-001-01", "asserts", "failure"}, {"CART-001-02", "crashes", "error"}} {
		selection := []string{"verify", "--requirement", "CART-001", "--criterion", check[0], "--profile", check[1]}
		_, approval, _ := strings.Cut(vt(append(selection, "--dry-run")...), "Approval: ")
		if output := vt(append(selection, "--approve", strings.TrimSpace(approval))...); !strings.Contains(output, "Result: FAILED ("+check[2]+")") {
			t.Fatalf("%s: %s", check[1], output)
		}
	}
	for _, args := range [][]string{
		{"status"}, {"status", "--format", "json"}, {"report", "--format", "json"}, {"report", "--format", "markdown"},
		{"report", "--format", "html"}, {"history", "--format", "json", "CART-001"}, {"history", "CART-001"},
		{"requirement", "--format", "json", "CART-001"}, {"requirement", "CART-001"},
	} {
		// JSON output may be indented or compact.
		output := strings.ReplaceAll(vt(args...), `": "`, `":"`)
		for _, kind := range []string{"failure", "error"} {
			want := "FAILED (" + kind + ")"
			if strings.Contains(strings.Join(args, " "), "json") {
				want = `"failure_kind":"` + kind + `"`
			}
			if !strings.Contains(output, want) {
				t.Errorf("vt %v lacks %q:\n%s", args, want, output)
			}
		}
	}
	// The MCP failure list names the element too.
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	server := exec.Command(executable, "-test.run=^TestMCPServerSubprocess$", "--", root)
	server.Dir = filepath.Dir(root)
	session, err := mcp.NewClient(&mcp.Implementation{Name: "vt-test", Version: "1"}, nil).
		Connect(ctx, &mcp.CommandTransport{Command: server}, nil)
	if err != nil {
		t.Fatal(err)
	}
	failures, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "list_failed_verifications"})
	session.Close()
	if err != nil || failures.IsError {
		t.Fatalf("list_failed_verifications: %v %+v", err, failures)
	}
	listed, _ := json.Marshal(failures.StructuredContent)
	for _, kind := range []string{"failure", "error"} {
		if !strings.Contains(string(listed), `"failure_kind":"`+kind+`"`) {
			t.Errorf("MCP failures lack the %s kind: %s", kind, listed)
		}
	}
	// Signed bundles carry the failure kind to another clone.
	bundle := filepath.Join(t.TempDir(), "run.zip")
	t.Setenv(project.DefaultSigningKey, strings.TrimSpace(string(private)))
	vt("evidence", "export", "--revision", "HEAD", "--output", bundle)
	target := filepath.Join(t.TempDir(), "clone")
	if output, err := exec.Command("git", "-c", "core.autocrlf=false", "clone", "--quiet", root, target).CombinedOutput(); err != nil {
		t.Fatalf("git clone: %v\n%s", err, output)
	}
	vtIn(target, "init")
	vtIn(target, "requirements", "import", "--apply")
	vtIn(target, "evidence", "import", bundle)
	history := vtIn(target, "history", "CART-001")
	for _, kind := range []string{"failure", "error"} {
		if !strings.Contains(history, "FAILED ("+kind+")  imported from ci@") {
			t.Errorf("imported history lacks the %s kind:\n%s", kind, history)
		}
	}
}

// TestJUnitReportSubprocess writes a JUnit XML report whose only case fails
// with the given element, then exits with a failing status.
func TestJUnitReportSubprocess(t *testing.T) {
	at := slices.Index(os.Args, "--")
	if at == -1 || at+2 >= len(os.Args) {
		return
	}
	element, dir := os.Args[at+1], os.Args[at+2]
	name := map[string]string{"failure": "asserts", "error": "crashes"}[element]
	report := fmt.Sprintf(`<testsuite><testcase classname="demo" name="%s"><%s message="boom"/></testcase></testsuite>`, name, element)
	if err := os.WriteFile(filepath.Join(dir, "report.xml"), []byte(report), 0o600); err != nil {
		t.Fatal(err)
	}
	os.Exit(1)
}
