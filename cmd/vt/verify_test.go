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

	"veritrellis/internal/project"
)

func TestApprovedVerification(t *testing.T) {
	root := t.TempDir()
	marker := filepath.Join(t.TempDir(), "started")
	assertIdle := func() {
		t.Helper()
		if _, err := os.Stat(marker); !os.IsNotExist(err) {
			t.Fatalf("unexpected runner invocation: %v", err)
		}
	}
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
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, output)
		}
		return strings.TrimSpace(string(output))
	}
	vt := func(args ...string) (string, error) {
		t.Helper()
		var output bytes.Buffer
		err := run(context.Background(), args, func() (string, error) { return root, nil }, &output)
		return output.String(), err
	}
	ok := func(args ...string) string {
		t.Helper()
		output, err := vt(args...)
		if err != nil {
			t.Fatalf("vt %v: %v\n%s", args, err, output)
		}
		return output
	}
	write("openspec/specs/example/spec.md", "## Requirements\n\n### Requirement: REQ-001 Example\n\n#### Scenario: SC-001 Check\n\n#### Scenario: SC-002 Review\n")
	write("mapping.yaml", "requirements:\n  - id: REQ-001\n    criteria:\n      - id: SC-001\n        tests: [smoke]\n      - id: SC-002\n        manual: true\n")
	config := func(mode string) string {
		return fmt.Sprintf(`
[paths]
mappings = ["mapping.yaml"]

[security]
execution_mode = "local"
allow_network = true

[profiles.smoke]
selector = "smoke"
command = [%q, "-test.run=^TestVerificationSubprocess$", "--", %q, %q]
timeout_seconds = 10
`, filepath.ToSlash(executable), mode, filepath.ToSlash(marker))
	}
	write("veritrellis.toml", config("pass"))
	git("init", "--quiet")
	git("add", "openspec", "mapping.yaml", "veritrellis.toml")
	git("-c", "user.name=VeriTrellis", "-c", "user.email=vt@example.test", "-c", "commit.gpgsign=false", "commit", "-qm", "Fixture")
	revision := git("rev-parse", "HEAD")
	ok("init")
	ok("requirements", "import", "--apply")
	base := []string{"verify", "--requirement", "REQ-001", "--criterion", "SC-001", "--profile", "smoke"}
	preview := func() string {
		t.Helper()
		plan := ok(append(slices.Clone(base), "--dry-run")...)
		_, approval, found := strings.Cut(plan, "Approval: ")
		if !found {
			t.Fatalf("missing approval in %s", plan)
		}
		return strings.TrimSpace(approval)
	}
	approval := preview()
	assertIdle()
	var batch struct {
		Checks   []previewCheck       `json:"checks"`
		Excluded []project.BatchCheck `json:"excluded"`
		Approval string               `json:"approval"`
	}
	output := ok("verify", "--all", "--dry-run", "--format", "json")
	if err := json.Unmarshal([]byte(output), &batch); err != nil ||
		len(batch.Checks) != 1 || batch.Checks[0].Criterion != "SC-001" ||
		len(batch.Excluded) != 1 || batch.Excluded[0].Criterion != "SC-002" ||
		batch.Excluded[0].Reason != "manual review" || batch.Approval == "" || batch.Approval == approval {
		t.Fatalf("unexpected full-batch preview: %v\n%s", err, output)
	}
	status := func() project.Status {
		t.Helper()
		out := ok("status", "--format", "json")
		var result project.Status
		if err := json.Unmarshal([]byte(out), &result); err != nil || len(result.Requirements) != 1 {
			t.Fatalf("unexpected status: %v\n%s", err, out)
		}
		return result
	}
	if got := status(); got.Requirements[0].State != "NEEDS_REVIEW" || got.CriterionCounts["PENDING"] != 2 {
		t.Fatalf("requirement should be pending before execution: %+v", got)
	}
	if _, err := vt(base...); err == nil || !strings.Contains(err.Error(), "BLOCKED") {
		t.Fatalf("expected unapproved execution to be blocked, got %v", err)
	}
	if strings.Contains(ok("requirement", "REQ-001"), "Historical evidence") {
		t.Fatal("preview or unapproved execution produced evidence")
	}
	write("untracked.txt", "dirty")
	assertIdle()
	if _, err := vt(append(slices.Clone(base), "--approve", approval)...); err == nil || !strings.Contains(err.Error(), "clean Git worktree") {
		t.Fatalf("expected dirty worktree to be rejected, got %v", err)
	}
	if err := os.Remove(filepath.Join(root, "untracked.txt")); err != nil {
		t.Fatal(err)
	}
	assertIdle()
	if strings.Contains(ok("requirement", "REQ-001"), "Historical evidence") {
		t.Fatal("dirty run wrote evidence")
	}
	if out := ok(append(slices.Clone(base), "--approve", approval)...); !strings.Contains(out, "Result: PASSED") {
		t.Fatalf("unexpected result: %s", out)
	}
	if history := ok("requirement", "REQ-001"); !strings.Contains(history, "PASSED smoke at commit "+revision) {
		t.Fatalf("missing evidence: %s", history)
	}
	if err := os.Remove(marker); err != nil {
		t.Fatal(err)
	}
	current := status().Requirements[0].Criteria[0]
	if current.ID != "SC-001" || len(current.Checks) != 1 || current.Checks[0].Selector != "smoke" || len(current.Checks[0].Evidence) != 1 || current.Checks[0].Evidence[0].Profile != "smoke" || current.Checks[0].Evidence[0].Result != "PASSED" {
		t.Fatalf("incorrect current check attribution: %+v", current)
	}
	if got := status(); got.Revision != revision || got.Requirements[0].State != "PARTIALLY_VERIFIED" ||
		got.CriterionCounts["VERIFIED"] != 1 || got.CriterionCounts["PENDING"] != 1 || got.Requirements[0].Criteria[1].State != "PENDING" || !got.Requirements[0].Criteria[1].Manual {
		t.Fatalf("manual criterion should remain pending after the automated pass: %+v", got)
	}
	reviewArgs := func(criterion, result string) []string {
		return []string{"evidence", "add-manual", "--requirement", "REQ-001", "--criterion", criterion,
			"--author", "Reviewer", "--result", result, "--description", "Inspected the observed result."}
	}
	if _, err := vt(reviewArgs("SC-001", "passed")...); err == nil || !strings.Contains(err.Error(), "not configured for manual review") {
		t.Fatalf("expected rejection for the automated criterion, got %v", err)
	}
	if strings.Contains(ok("requirement", "REQ-001"), "Historical manual review") {
		t.Fatal("rejected review stored evidence")
	}
	ok(reviewArgs("SC-002", "passed")...)
	if got := status(); got.Requirements[0].State != "VERIFIED" || got.CriterionCounts["VERIFIED"] != 2 ||
		got.Requirements[0].Criteria[1].ManualReview == nil || got.Requirements[0].Criteria[1].ManualReview.Author != "Reviewer" ||
		got.Requirements[0].Criteria[1].ManualReview.Recorded == "" || got.Requirements[0].Criteria[1].ManualReview.Revision != revision ||
		got.Requirements[0].Criteria[1].ManualReview.Description != "Inspected the observed result." {
		t.Fatalf("expected the current review to complete verification: %+v", got)
	}
	ok(reviewArgs("SC-002", "failed")...)
	if got := status(); got.Requirements[0].State != "FAILED" || got.Requirements[0].Criteria[1].State != "FAILED" {
		t.Fatalf("expected the latest review to take precedence: %+v", got)
	}
	if out := ok("requirement", "REQ-001"); !strings.Contains(out, "Historical manual review 1: PASSED by Reviewer at commit "+revision) ||
		!strings.Contains(out, "Historical manual review 2: FAILED by Reviewer at commit "+revision) {
		t.Fatalf("expected both manual reviews in history:\n%s", out)
	}
	html := ok("report", "--format", "html")
	if !strings.Contains(html, "<caption>Manual reviews</caption>") ||
		!strings.Contains(html, "<td>Current</td><td>FAILED</td>") ||
		!strings.Contains(html, "<td>Historical</td><td>PASSED</td>") ||
		!strings.Contains(html, "Inspected the observed result.") {
		t.Fatal("HTML report is missing current or historical manual evidence")
	}
	write("veritrellis.toml", config("fail"))
	git("add", "veritrellis.toml")
	git("-c", "user.name=VeriTrellis", "-c", "user.email=vt@example.test", "-c", "commit.gpgsign=false", "commit", "-qm", "Changed profile")
	if got := status(); got.Revision == revision || got.Requirements[0].State != "NEEDS_REVIEW" ||
		got.CriterionCounts["VERIFIED"] != 0 || got.Requirements[0].Criteria[0].State != "PENDING" || got.Requirements[0].Criteria[1].ManualReview != nil {
		t.Fatalf("older evidence should not verify the new revision: %+v", got)
	}
	if _, err := vt(append(slices.Clone(base), "--approve", approval)...); err == nil || !strings.Contains(err.Error(), "approval does not match") {
		t.Fatalf("expected stale approval to be rejected, got %v", err)
	}
	if !strings.Contains(ok("requirement", "REQ-001"), "PASSED smoke at commit "+revision) {
		t.Fatal("previous evidence disappeared")
	}
	assertIdle()
	out, err := vt(append(slices.Clone(base), "--approve", preview())...)
	if err == nil || !strings.Contains(out, "Result: FAILED") {
		t.Fatalf("expected a recorded failure and nonzero status, got %v: %s", err, out)
	}
	if history := ok("requirement", "REQ-001"); !strings.Contains(history, "FAILED smoke at commit "+git("rev-parse", "HEAD")) ||
		!strings.Contains(history, "PASSED smoke at commit "+revision) {
		t.Fatalf("expected both historical outcomes: %s", history)
	}
	if got := status(); got.Requirements[0].State != "FAILED" || got.CriterionCounts["FAILED"] != 1 {
		t.Fatalf("current failure should fail the requirement: %+v", got)
	}
}

func TestVerificationSubprocess(t *testing.T) {
	at := slices.Index(os.Args, "--")
	if at == -1 || at+1 >= len(os.Args) {
		return
	}
	if at+2 < len(os.Args) {
		if err := os.WriteFile(os.Args[at+2], []byte("started"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if os.Args[at+1] == "fail" {
		os.Exit(1)
	}
	if os.Args[at+1] == "from-file" {
		data, err := os.ReadFile("behavior.txt")
		if err != nil || strings.TrimSpace(string(data)) != "pass" {
			os.Exit(1)
		}
	}
}
