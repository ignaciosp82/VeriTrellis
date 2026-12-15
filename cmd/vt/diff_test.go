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

func TestChangedVerificationReportsRegression(t *testing.T) {
	root := t.TempDir()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	write := func(name, content string) {
		t.Helper()
		file := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		data, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, data)
		}
		return strings.TrimSpace(string(data))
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
	ok("integrate", "--agent", "claude-code")
	ok("integrate", "--agent", "codex")
	ok("integrate", "--agent", "opencode")
	claudeSkill := ".claude/skills/veritrellis/SKILL.md"
	sharedSkill := ".agents/skills/veritrellis/SKILL.md"
	bundled := readFile(t, filepath.Join(root, sharedSkill))
	if bundled == "" || readFile(t, filepath.Join(root, claudeSkill)) != bundled {
		t.Fatal("agents did not receive the same skill")
	}
	write(sharedSkill, "local edit")
	if _, err := vt("integrate", "--agent", "opencode"); err == nil ||
		readFile(t, filepath.Join(root, sharedSkill)) != "local edit" {
		t.Fatalf("installation did not preserve the edited skill: %v", err)
	}
	write(sharedSkill, bundled)
	write("openspec/specs/example/spec.md", "## Requirements\n\n### Requirement: REQ-001 Example\n\n#### Scenario: SC-001 Changed\n\n#### Scenario: SC-002 Unrelated\n\n#### Scenario: SC-003 Reviewed\n")
	write("tasks.yaml", "tasks:\n  - id: TASK-001\n    title: Update behavior\n    files: [behavior.txt]\n  - id: TASK-002\n    title: Maintain interface <script>alert(1)</script>\n    source: work/tasks.md\n    files: [other.txt]\n")
	write("mapping.yaml", "requirements:\n  - id: REQ-001\n    tasks: [TASK-002]\n    criteria:\n      - id: SC-001\n        tests: [changed]\n        tasks: [TASK-001, TASK-001]\n      - id: SC-002\n        tests: [unchanged]\n      - id: SC-003\n        manual: true\n")
	write("work/tasks.md", "# Tasks\n")
	write("veritrellis.toml", fmt.Sprintf(`
[paths]
mappings = ["mapping.yaml", "tasks.yaml"]

[security]
execution_mode = "local"
allow_network = true

[profiles.changed]
evidence_type = "test"
selector = "changed"
command = [%q, "-test.run=^TestVerificationSubprocess$", "--", "from-file"]
timeout_seconds = 10

[profiles.unrelated]
selector = "unchanged"
command = [%q, "-test.run=^TestVerificationSubprocess$", "--", "pass"]
timeout_seconds = 10
`, filepath.ToSlash(executable), filepath.ToSlash(executable)))
	write("behavior.txt", "pass")
	write("other.txt", "stable")
	commit := func(message string) {
		t.Helper()
		git("add", claudeSkill, sharedSkill, "openspec", "mapping.yaml", "tasks.yaml", "work", "veritrellis.toml", "behavior.txt", "other.txt", "unknown.txt")
		git("-c", "user.name=VeriTrellis", "-c", "user.email=vt@example.test", "-c", "commit.gpgsign=false", "commit", "-qm", message)
	}
	write("unknown.txt", "first")
	git("init", "--quiet")
	// Preserve the installed skill's bytes when the source checkout uses CRLF.
	git("config", "--local", "core.autocrlf", "false")
	commit("Baseline")
	base := git("rev-parse", "HEAD")
	ok("init")
	ok("requirements", "import", "--apply")
	var requirementDetails project.RequirementDetails
	detailsJSON := ok("requirement", "--format", "json", "REQ-001")
	if err := json.Unmarshal([]byte(detailsJSON), &requirementDetails); err != nil ||
		len(requirementDetails.Criteria) != 3 || len(requirementDetails.Criteria[0].Tests) != 1 ||
		requirementDetails.Criteria[0].Tests[0].Selector != "changed" {
		t.Fatalf("missing criterion mapping: %v\n%s", err, detailsJSON)
	}
	var initialReport project.VerificationReport
	initialJSON := ok("report", "--format", "json")
	if err := json.Unmarshal([]byte(initialJSON), &initialReport); err != nil || initialReport.Comparison != nil || initialReport.Evolution != nil ||
		!strings.Contains(initialReport.ComparisonIssue, "HEAD^") || len(initialReport.Requirements) != 1 {
		t.Fatalf("report should explain the missing base and retain status: %v\n%s", err, initialJSON)
	}
	approve := func(args []string) (string, string) {
		t.Helper()
		preview := ok(append(slices.Clone(args), "--dry-run")...)
		_, approval, found := strings.Cut(preview, "Approval: ")
		if !found {
			t.Fatalf("no approval in preview:\n%s", preview)
		}
		var structured struct {
			Approval string         `json:"approval"`
			Checks   []previewCheck `json:"checks"`
		}
		payload := ok(append(slices.Clone(args), "--dry-run", "--format", "json")...)
		if err := json.Unmarshal([]byte(payload), &structured); err != nil ||
			structured.Approval != strings.TrimSpace(approval) || len(structured.Checks) != 1 ||
			structured.Checks[0].Criterion != "SC-001" || structured.Checks[0].Selector != "changed" ||
			len(structured.Checks[0].Command) == 0 {
			t.Fatalf("unexpected structured preview: %v\n%s", err, payload)
		}
		return preview, structured.Approval
	}
	profile := []string{"verify", "--requirement", "REQ-001", "--criterion", "SC-001", "--profile", "changed"}
	review := func(result string) {
		t.Helper()
		ok("evidence", "add-manual", "--requirement", "REQ-001", "--criterion", "SC-003", "--author", "Reviewer",
			"--result", result, "--description", "Reviewed behavior")
	}
	_, baseApproval := approve(profile)
	ok(append(profile, "--approve", baseApproval)...)
	review("passed")
	verified := ok("report", "--format", "json")
	var verifiedReport project.VerificationReport
	if err := json.Unmarshal([]byte(verified), &verifiedReport); err != nil ||
		len(verifiedReport.Requirements) != 1 || verifiedReport.Requirements[0].Criteria[0].State != "VERIFIED" ||
		len(verifiedReport.Requirements[0].Criteria[0].Evidence) != 1 ||
		!verifiedReport.Requirements[0].Criteria[0].Evidence[0].Current || verifiedReport.Requirements[0].Criteria[0].Evidence[0].Type != "test" || verifiedReport.Summary.DirectTestCriteria != 1 {
		t.Fatalf("approved mapping did not produce current evidence: %v\n%s", err, verified)
	}
	write("behavior.txt", "fail")
	write("unknown.txt", "second")
	commit("Regression")
	regression := git("rev-parse", "HEAD")
	args := []string{"verify", "--changed", "--base", base}
	preview, approval := approve(args)
	if !strings.Contains(preview, "Selected: REQ-001 / SC-001 [changed]") ||
		strings.Contains(preview, "Selected: REQ-001 / SC-002") || !strings.Contains(preview, "Unknown impact: unknown.txt") {
		t.Fatalf("unexpected batch preview:\n%s", preview)
	}
	if details := ok("requirement", "REQ-001"); strings.Count(details, "Historical evidence") != 1 {
		t.Fatalf("preview created evidence:\n%s", details)
	}
	details := ok("requirement", "REQ-001")
	for _, line := range []string{"Criterion: SC-001 Changed", "Mapped test: changed", "PASSED changed at commit " + base, "Task: TASK-002 Maintain interface", "Task source: work/tasks.md",
		"Task: TASK-001 Update behavior (declared in tasks.yaml, linked from mapping.yaml)", "Implementation file: behavior.txt"} {
		if !strings.Contains(details, line) {
			t.Fatalf("missing traceability for %q:\n%s", line, details)
		}
	}
	if _, err := vt(append(slices.Clone(args), "--approve", baseApproval)...); err == nil || !strings.Contains(err.Error(), "BLOCKED") {
		t.Fatalf("single-check approval incorrectly authorized batch: %v", err)
	}
	result, err := vt(append(args, "--approve", approval)...)
	if err == nil || !strings.Contains(result, "REGRESSION REQ-001 / SC-001 changed") {
		t.Fatalf("expected a detected regression, got %v:\n%s", err, result)
	}
	var diff project.RevisionDiff
	out := ok("diff", "--format", "json")
	if err := json.Unmarshal([]byte(out), &diff); err != nil || len(diff.Checks) != 2 || diff.Base != base {
		t.Fatalf("unexpected diff: %v\n%s", err, out)
	}
	for _, check := range diff.Checks {
		switch check.Criterion {
		case "SC-001":
			if check.State != "REGRESSION" || check.BaseEvidence == 0 || check.HeadEvidence == 0 {
				t.Fatalf("regression lacks evidence: %+v", check)
			}
			checkMCP(t, root, executable, ok("status", "--format", "json"), check.HeadEvidence)
		case "SC-002":
			if check.State != "NOT_RUN" || check.Affected {
				t.Fatalf("unrelated check was selected: %+v", check)
			}
		}
	}
	review("failed")
	database := filepath.Join(root, ".veritrellis", "state.db")
	beforeReport := readFile(t, database)
	var report project.VerificationReport
	out = ok("report", "--format", "json", "--base", base)
	if err := json.Unmarshal([]byte(out), &report); err != nil || report.Comparison == nil ||
		report.Summary.ConfirmedRegressions != 1 || report.Summary.CurrentTestOutcomes["FAILED"] != 1 ||
		len(report.Requirements) != 1 || report.Requirements[0].State != "FAILED" {
		t.Fatalf("unexpected JSON report: %v\n%s", err, out)
	}
	requirement := report.Requirements[0]
	criterion := requirement.Criteria[0]
	if len(requirement.Tasks) != 1 || requirement.Tasks[0].ID != "TASK-002" ||
		len(criterion.Tasks) != 1 || criterion.Tasks[0].ID != "TASK-001" ||
		!slices.Equal(criterion.Tasks[0].Files, []string{"behavior.txt"}) ||
		criterion.Tasks[0].DeclaredIn != "tasks.yaml" || !slices.Equal(criterion.Tasks[0].LinkedFrom, []string{"mapping.yaml"}) {
		t.Fatalf("unexpected report traceability:\n%s", out)
	}
	evidence := criterion.Evidence
	if len(evidence) != 2 || !evidence[0].Current || evidence[0].Result != "FAILED" ||
		evidence[1].Current || evidence[1].Revision != base || evidence[1].Result != "PASSED" {
		t.Fatalf("expected current and historical evidence, got %+v", evidence)
	}
	markdown := ok("report", "--format", "markdown", "--base", base)
	for _, line := range []string{
		"FAILED · openspec/specs/example/spec.md:",
		"- Task: TASK-002 Maintain interface",
		"- Task: TASK-001 Update behavior",
		"  - Implementation file: behavior.txt",
		fmt.Sprintf("</a>%d | Current | FAILED | %s |", evidence[0].ID, report.Revision),
		fmt.Sprintf("</a>%d | Historical | PASSED | %s |", evidence[1].ID, base),
		fmt.Sprintf("| REQ-001 | SC-001 | changed | changed | REGRESSION | %d | %d |", evidence[1].ID, evidence[0].ID),
	} {
		if !strings.Contains(markdown, line) {
			t.Fatalf("Markdown and JSON differ for %q:\n%s", line, markdown)
		}
	}
	html := ok("report", "--format", "html", "--base", base)
	for _, line := range []string{
		"<!doctype html>",
		`<span class="state">FAILED</span>`,
		"Maintain interface &lt;script&gt;alert(1)&lt;/script&gt;",
		"Implementation file: <code>behavior.txt</code>",
		"<dt>Confirmed regressions</dt><dd>1</dd>",
		fmt.Sprintf("<td>%d</td><td>Current</td><td>FAILED</td>", evidence[0].ID),
		fmt.Sprintf("<td>%d</td><td>Historical</td><td>PASSED</td>", evidence[1].ID),
		fmt.Sprintf("<td>REGRESSION</td><td>%d</td><td>%d</td>", evidence[1].ID, evidence[0].ID),
	} {
		if !strings.Contains(html, line) {
			t.Fatalf("HTML report is missing %q", line)
		}
	}
	if strings.Count(html, "<script") != 2 || !strings.Contains(html, "<script>"+dashboardJS+"</script>") {
		t.Fatal("HTML report rendered project data as script markup")
	}
	checkEvolutionFormats(t, report, markdown, html, "REGRESSION", "PASSED", "FAILED")
	if afterReport := readFile(t, database); beforeReport != afterReport {
		t.Fatal("report changed the verification database")
	}
	allPreview := ok("verify", "--all", "--dry-run")
	_, allApproval, found := strings.Cut(allPreview, "Approval: ")
	if !found || !strings.Contains(allPreview, "Selected: REQ-001 / SC-002 [unrelated]") {
		t.Fatalf("full batch missed an unchanged criterion: %s", allPreview)
	}
	if _, err := vt("verify", "--all", "--approve", approval); err == nil || !strings.Contains(err.Error(), "BLOCKED") {
		t.Fatalf("changed batch approval authorized the full batch: %v", err)
	}
	fullResult, err := vt("verify", "--all", "--approve", strings.TrimSpace(allApproval))
	if err == nil || !strings.Contains(fullResult, "FAILED REQ-001 / SC-001") ||
		!strings.Contains(fullResult, "PASSED REQ-001 / SC-002") {
		t.Fatalf("full batch should finish after a failed check: %v\n%s", err, fullResult)
	}
	var fullReport project.VerificationReport
	out = ok("report", "--format", "json")
	if err := json.Unmarshal([]byte(out), &fullReport); err != nil ||
		fullReport.Summary.CurrentTestOutcomes["PASSED"] != 1 || fullReport.Summary.CurrentTestOutcomes["FAILED"] != 1 {
		t.Fatalf("missing current batch evidence: %v\n%s", err, out)
	}
	write("behavior.txt", "pass")
	commit("Recover behavior")
	_, recoveryApproval := approve(profile)
	ok(append(profile, "--approve", recoveryApproval)...)
	review("passed")
	var recovered project.VerificationReport
	if err := json.Unmarshal([]byte(ok("report", "--format", "json", "--base", regression)), &recovered); err != nil {
		t.Fatal(err)
	}
	checkEvolutionFormats(t, recovered, ok("report", "--base", regression), ok("report", "--format", "html", "--base", regression), "FIXED", "FAILED", "PASSED")

	recovery := git("rev-parse", "HEAD")
	config := readFile(t, filepath.Join(root, "veritrellis.toml"))
	write("veritrellis.toml", strings.Replace(config, "timeout_seconds = 10", "timeout_seconds = 11", 1))
	commit("Change execution context")
	var incompatible project.VerificationReport
	if err := json.Unmarshal([]byte(ok("report", "--format", "json", "--base", recovery)), &incompatible); err != nil {
		t.Fatal(err)
	}
	if incompatible.Evolution == nil || incompatible.Evolution.Counts["INCOMPARABLE"] != 1 ||
		incompatible.Evolution.Counts["REGRESSION"] != 0 || incompatible.Evolution.Counts["FIXED"] != 0 {
		t.Fatalf("expected the changed context to make historical evidence incomparable: %+v", incompatible.Evolution)
	}
	write("mapping.yaml", "requirements:\n  - id: REQ-001\n    tasks: [TASK-UNKNOWN]\n")
	if _, err := vt("requirement", "REQ-001"); err == nil ||
		!strings.Contains(err.Error(), `mapping "mapping.yaml": unknown task "TASK-UNKNOWN"`) {
		t.Fatalf("expected a diagnostic for an undefined task: %v", err)
	}
}

func checkEvolutionFormats(t *testing.T, report project.VerificationReport, markdown, html, state, before, after string) {
	t.Helper()
	evolution := report.Evolution
	if evolution == nil || evolution.Base != report.Comparison.Base || evolution.Head != report.Revision ||
		len(evolution.Requirements) != 1 || evolution.Requirements[0].ID != "REQ-001" ||
		evolution.Counts[state] != 2 || evolution.Counts["MISSING_EVIDENCE"] != 1 {
		t.Fatalf("unexpected evolution summary: %+v", evolution)
	}
	for _, change := range evolution.Requirements[0].Changes {
		if change.Criterion == "SC-002" {
			if change.State != "MISSING_EVIDENCE" || change.Head != nil || change.Reason == "" {
				t.Fatalf("unexpected incomplete check: %+v", change)
			}
			continue
		}
		if change.State != state || change.Base == nil || change.Base.Result != before || change.Head == nil || change.Head.Result != after {
			t.Fatalf("unexpected transition: %+v", change)
		}
		for _, reference := range []*project.EvolutionEvidenceRef{change.Base, change.Head} {
			fragment := fmt.Sprintf("#evidence-%s-%d", change.Kind, reference.ID)
			label := fmt.Sprintf("%s #%d", reference.Result, reference.ID)
			anchor := strings.TrimPrefix(fragment, "#")
			if reference.Fragment != fragment || !strings.Contains(markdown, "["+label+"]("+fragment+")") ||
				!strings.Contains(markdown, `id="`+anchor+`"`) || !strings.Contains(html, `href="`+fragment+`">`+label) ||
				!strings.Contains(html, `id="`+anchor+`"`) {
				t.Fatalf("missing evidence link or target for %s", fragment)
			}
		}
	}
}
