package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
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
