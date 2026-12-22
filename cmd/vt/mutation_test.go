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
	"strconv"
	"strings"
	"testing"

	"veritrellis/internal/project"
)

// TestMutationReportEvidence runs recorded Stryker reports through vt verify,
// applies mutation.minimum_score, and keeps the report in history, reports and
// evidence bundles.
func TestMutationReportEvidence(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	write := func(root, name, content string) {
		t.Helper()
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	git := func(root string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=VeriTrellis", "-c", "user.email=vt@example.test", "-c", "commit.gpgsign=false"}, args...)...)
		cmd.Dir = root
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, output)
		}
	}
	vtIn := func(root string, args ...string) (string, error) {
		var output bytes.Buffer
		err := run(context.Background(), args, func() (string, error) { return root, nil }, &output)
		return output.String(), err
	}
	okIn := func(root string, args ...string) string {
		t.Helper()
		output, err := vtIn(root, args...)
		if err != nil {
			t.Fatalf("vt %v: %v\n%s", args, err, output)
		}
		return output
	}
	keys := t.TempDir()
	_, public, _ := strings.Cut(okIn(keys, "evidence", "keygen", "--output", "ci.key"), "signer = ")
	private, err := os.ReadFile(filepath.Join(keys, "ci.key"))
	if err != nil {
		t.Fatal(err)
	}

	root := t.TempDir()
	for _, name := range []string{"stryker-strong.json", "stryker-weak.json"} {
		data, err := os.ReadFile(filepath.Join("..", "..", "examples", "mutation-report", "fixtures", name))
		if err != nil {
			t.Fatal(err)
		}
		write(root, "fixtures/"+name, string(data))
	}
	write(root, "openspec/specs/discounts/spec.md", "## Requirements\n\n### Requirement: DSC-001 Discounts\n\n"+
		"#### Scenario: DSC-001-01 Strong tests\n\n#### Scenario: DSC-001-02 Weak tests\n\n#### Scenario: DSC-001-03 No report\n")
	write(root, "mapping.yaml", "requirements:\n  - id: DSC-001\n    criteria:\n"+
		"      - id: DSC-001-01\n        tests: [strong/discount.mjs]\n"+
		"      - id: DSC-001-02\n        tests: [weak/discount.mjs]\n"+
		"      - id: DSC-001-03\n        tests: [missing]\n")
	profile := func(name, selector, fixture string) string {
		return fmt.Sprintf(`
[profiles.%s]
selector = %q
command = [%q, "-test.run=^TestMutationSubprocess$", "--", %q, "{report_dir}", "0"]
result_format = "mutation-json"
timeout_seconds = 30
`, name, selector, filepath.ToSlash(executable), fixture)
	}
	config := func(mutation string) string {
		return fmt.Sprintf(`[project]
name = "discounts"
root = "."
id = %q

[paths]
mappings = ["mapping.yaml"]

[security]
execution_mode = "local"
allow_network = true

%s

[evidence.trust]
match = "portable"

[evidence.trust.keys]
ci = %q
`, portabilityProjectID, mutation, strings.Trim(strings.TrimSpace(public), `"`)) +
			profile("strong", "strong/discount.mjs", "fixtures/stryker-strong.json") +
			profile("weak", "weak/discount.mjs", "fixtures/stryker-weak.json") +
			profile("missing", "missing", "")
	}
	write(root, "veritrellis.toml", config("[mutation]\nminimum_score = 80"))
	git(root, "init", "--quiet")
	git(root, "config", "core.autocrlf", "false")
	git(root, "add", ".")
	git(root, "commit", "-qm", "Fixture")
	okIn(root, "init")
	okIn(root, "requirements", "import", "--apply")

	weak := []string{"verify", "--requirement", "DSC-001", "--criterion", "DSC-001-02", "--profile", "weak"}
	preview := okIn(root, append(slices.Clone(weak), "--dry-run")...)
	if !strings.Contains(preview, "Result format: mutation-json (passes at a score of 80% or more)") || !strings.Contains(preview, `"{report_dir}"`) {
		t.Fatalf("unexpected preview:\n%s", preview)
	}
	var batch struct {
		Approval string `json:"approval"`
		Checks   []struct {
			MinimumScore int `json:"minimum_score"`
		} `json:"checks"`
	}
	if err := json.Unmarshal([]byte(okIn(root, "verify", "--all", "--dry-run", "--format", "json")), &batch); err != nil {
		t.Fatal(err)
	}
	if len(batch.Checks) != 3 || batch.Checks[0].MinimumScore != 80 {
		t.Fatalf("unexpected batch preview: %+v", batch)
	}
	output, err := vtIn(root, "verify", "--all", "--approve", batch.Approval)
	if err == nil {
		t.Fatalf("a low score and a missing report must fail the batch:\n%s", output)
	}
	survivor := "Survived weak/discount.mjs:2:7 ConditionalExpression -> true, covered by discount.test.mjs"
	for _, want := range []string{
		"Result: PASSED DSC-001 / DSC-001-01 [strong]",
		"  Mutation score: 85.71% (minimum 80%), 6 killed, 1 survived, 0 without coverage · StrykerJS 10.2.0\n",
		"Result: FAILED DSC-001 / DSC-001-02 [weak]",
		"  Mutation score: 50.00% (minimum 80%), 3 killed, 3 survived, 1 without coverage · StrykerJS 10.2.0\n    " + survivor + "\n",
		"Result: ERROR DSC-001 / DSC-001-03 [missing]",
		"  Mutation error: expected one JSON report in the report directory, found 0 (exit code 0)\n",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("missing %q in:\n%s", want, output)
		}
	}

	read := func(root string) []project.ReportEvidence {
		t.Helper()
		var report project.VerificationReport
		if err := json.Unmarshal([]byte(okIn(root, "report", "--format", "json")), &report); err != nil {
			t.Fatal(err)
		}
		var evidence []project.ReportEvidence
		for _, criterion := range report.Requirements[0].Criteria {
			evidence = append(evidence, criterion.Evidence[0])
		}
		return evidence
	}
	original := read(root)
	for _, item := range original {
		if item.Type != "analysis" || item.Mutation == nil || item.Mutation.MinimumScore != 80 {
			t.Fatalf("unexpected evidence %+v", item)
		}
	}
	if m := original[1].Mutation; m.Survived != 3 || m.Mutants[0].File != "weak/discount.mjs" || original[2].Mutation.Score != nil {
		t.Fatalf("unexpected mutation summary %+v", m)
	}
	// The badge and the JSON report agree with the recorded reports.
	score := func(want project.MutationScoreSummary, percent float64, message, color string) {
		t.Helper()
		var report project.VerificationReport
		if err := json.Unmarshal([]byte(okIn(root, "report", "--format", "json")), &report); err != nil {
			t.Fatal(err)
		}
		got := report.Summary.MutationScores
		if (got.Score == nil) != (percent < 0) || got.Score != nil && *got.Score != percent {
			t.Fatalf("score %v, want %v", got.Score, percent)
		}
		got.Score = nil
		if got != want {
			t.Fatalf("mutation scores %+v, want %+v", got, want)
		}
		dest := filepath.Join(t.TempDir(), "badges")
		okIn(root, "badges", "--format", "json", "--output", dest)
		var b badge
		if err := json.Unmarshal([]byte(readFile(t, filepath.Join(dest, "mutation.json"))), &b); err != nil {
			t.Fatal(err)
		}
		if b.Label != "mutation score" || b.Message != message || b.Color != color {
			t.Fatalf("mutation badge %+v, want %s %s", b, message, color)
		}
	}
	score(project.MutationScoreSummary{Targets: 3, Passing: 1, Failing: 1, Incomplete: 1, Killed: 9, Survived: 4}, 69.23, "69.2%", redBadge)
	markdown := okIn(root, "report", "--format", "markdown")
	if !strings.Contains(markdown, "- "+strings.ReplaceAll(survivor, ">", "&gt;")) {
		t.Fatalf("the Markdown report does not list the survivor:\n%s", markdown)
	}
	html := okIn(root, "report", "--format", "html")
	if !strings.Contains(html, strings.ReplaceAll(survivor, ">", "&gt;")) || !strings.Contains(html, "Mutation error: expected one JSON report") {
		t.Fatalf("the HTML report does not show the mutation report:\n%s", html)
	}

	// A signed bundle carries the report to another clone.
	t.Setenv(project.DefaultSigningKey, strings.TrimSpace(string(private)))
	bundle := filepath.Join(t.TempDir(), "mutation.zip")
	okIn(root, "evidence", "export", "--revision", "HEAD", "--output", bundle)
	target := filepath.Join(t.TempDir(), "clone")
	git(filepath.Dir(target), "-c", "core.autocrlf=false", "clone", "--quiet", root, target)
	okIn(target, "init")
	okIn(target, "requirements", "import", "--apply")
	if imported := okIn(target, "evidence", "import", bundle); !strings.Contains(imported, "Imported automated evidence: 3") {
		t.Fatalf("unexpected import:\n%s", imported)
	}
	if again := okIn(target, "evidence", "import", bundle); !strings.Contains(again, "Already present: 3") {
		t.Fatalf("reimport:\n%s", again)
	}
	for i, got := range read(target) {
		if !got.Current || got.Result != original[i].Result || encodeJSON(t, got.Mutation) != encodeJSON(t, original[i].Mutation) {
			t.Fatalf("imported %+v, want %+v", got, original[i])
		}
	}

	// The threshold is part of the plan: lowering it changes the approval and the outcome.
	_, before, _ := strings.Cut(preview, "Approval: ")
	write(root, "veritrellis.toml", config("[mutation]\nminimum_score = 50"))
	git(root, "commit", "-qam", "Accept half of the mutants")
	if _, err := vtIn(root, append(slices.Clone(weak), "--approve", strings.TrimSpace(before))...); err == nil {
		t.Fatal("the approval for another threshold was accepted")
	}
	_, approval, _ := strings.Cut(okIn(root, append(slices.Clone(weak), "--dry-run")...), "Approval: ")
	if result := okIn(root, append(slices.Clone(weak), "--approve", strings.TrimSpace(approval))...); !strings.Contains(result, "Result: PASSED") || !strings.Contains(result, "50.00% (minimum 50%)") {
		t.Fatalf("lower threshold:\n%s", result)
	}

	// Reports of the previous revision are not current.
	score(project.MutationScoreSummary{Targets: 3, Passing: 1, Incomplete: 2, Killed: 3, Survived: 3}, 50, "incomplete", greyBadge)

	// Green needs a current passing report of every mapped target.
	mapping := readFile(t, filepath.Join(root, "mapping.yaml"))
	write(root, "mapping.yaml", mapping[:strings.Index(mapping, "      - id: DSC-001-03")])
	git(root, "commit", "-qam", "Stop checking the missing report")
	if err := json.Unmarshal([]byte(okIn(root, "verify", "--all", "--dry-run", "--format", "json")), &batch); err != nil {
		t.Fatal(err)
	}
	okIn(root, "verify", "--all", "--approve", batch.Approval)
	score(project.MutationScoreSummary{Targets: 2, Passing: 2, Killed: 9, Survived: 4}, 69.23, "69.2%", greenBadge)

	// Without a threshold there is nothing to judge the score against.
	write(root, "veritrellis.toml", config(""))
	git(root, "commit", "-qam", "Drop the threshold")
	if _, err := vtIn(root, append(slices.Clone(weak), "--dry-run")...); err == nil || !strings.Contains(err.Error(), "mutation.minimum_score") {
		t.Fatalf("a missing threshold must block the profile: %v", err)
	}
	write(root, "veritrellis.toml", config("[mutation]\nminimum_score = 0"))
	if _, err := vtIn(root, "status"); err == nil || !strings.Contains(err.Error(), "mutation.minimum_score") {
		t.Fatalf("a threshold of zero must be rejected: %v", err)
	}
}

// TestMutationSubprocess stands in for a mutation testing tool: it writes a
// recorded report, moved to the directory of the selector, and exits with the
// given status. Without a report it only exits.
func TestMutationSubprocess(t *testing.T) {
	at := slices.Index(os.Args, "--")
	if at == -1 || at+3 >= len(os.Args) {
		return
	}
	fixture, dir := os.Args[at+1], os.Args[at+2]
	if dir != os.Getenv("VT_REPORT_DIR") {
		t.Fatalf("report directory %q, VT_REPORT_DIR %q", dir, os.Getenv("VT_REPORT_DIR"))
	}
	if fixture != "" {
		data, err := os.ReadFile(fixture)
		if err != nil {
			t.Fatal(err)
		}
		root, err := os.Getwd()
		if err != nil {
			t.Fatal(err)
		}
		_, kind, _ := strings.Cut(strings.TrimSuffix(filepath.Base(fixture), ".json"), "-")
		report := strings.Replace(string(data), "/project", filepath.ToSlash(filepath.Join(root, kind)), 1)
		if err := os.WriteFile(filepath.Join(dir, "mutation.json"), []byte(report), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	code, err := strconv.Atoi(os.Args[at+3])
	if err != nil {
		t.Fatal(err)
	}
	os.Exit(code)
}
