package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"veritrellis/internal/project"
)

func TestReleaseVerification(t *testing.T) {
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
	release := func(want error, args ...string) project.ReleaseAssessment {
		t.Helper()
		output, err := vt(append([]string{"release", "verify", "--format", "json"}, args...)...)
		if !errors.Is(err, want) && !(want == nil && err == nil) {
			t.Fatalf("release verify %v: got %v, want %v\n%s", args, err, want, output)
		}
		var assessment project.ReleaseAssessment
		if err := json.Unmarshal([]byte(output), &assessment); err != nil {
			t.Fatalf("invalid assessment: %v\n%s", err, output)
		}
		return assessment
	}
	commit := func(message, tag string) string {
		t.Helper()
		git("add", "-A")
		git("-c", "user.name=VeriTrellis", "-c", "user.email=vt@example.test", "-c", "commit.gpgsign=false", "commit", "-qm", message)
		git("tag", tag)
		return git("rev-parse", "HEAD")
	}
	approveAll := func() {
		t.Helper()
		preview := ok("verify", "--all", "--dry-run")
		_, approval, found := strings.Cut(preview, "Approval: ")
		if !found {
			t.Fatalf("no approval in preview:\n%s", preview)
		}
		// A failing check still records evidence; the release decision reads it.
		vt("verify", "--all", "--approve", strings.TrimSpace(approval))
		ok("evidence", "add-manual", "--requirement", "REQ-001", "--criterion", "SC-002", "--author", "Reviewer",
			"--result", "passed", "--description", "Reviewed the release notes")
	}
	write("openspec/specs/example/spec.md", "## Requirements\n\n### Requirement: REQ-001 Example\n\n#### Scenario: SC-001 Behavior\n\n#### Scenario: SC-002 Reviewed\n")
	write("mapping.yaml", "requirements:\n  - id: REQ-001\n    criteria:\n      - id: SC-001\n        tests: [behavior]\n      - id: SC-002\n        manual: true\n")
	write("veritrellis.toml", fmt.Sprintf(`
[paths]
mappings = ["mapping.yaml"]

[security]
execution_mode = "local"
allow_network = true

[profiles.behavior]
evidence_type = "test"
selector = "behavior"
command = [%q, "-test.run=^TestVerificationSubprocess$", "--", "from-file"]
timeout_seconds = 10
`, filepath.ToSlash(executable)))
	write("behavior.txt", "pass")
	write("notes.txt", "first")
	git("init", "--quiet")
	git("config", "--local", "core.autocrlf", "false")
	write(".gitignore", ".veritrellis/\n")
	previous := commit("Release 1.0.0", "v1.0.0")
	ok("init")
	ok("requirements", "import", "--apply")
	approveAll()

	write("notes.txt", "second")
	candidate := commit("Candidate", "v1.1.0-rc.1")
	if _, err := vt("release", "verify"); err == nil || !strings.Contains(err.Error(), "--base") {
		t.Fatalf("a base revision must be required: %v", err)
	}
	if _, err := vt("release", "verify", "--base", "v1.0.0", "--target", "v1.0.0"); err == nil || !strings.Contains(err.Error(), "check out the target") {
		t.Fatalf("a target other than the worktree must be rejected: %v", err)
	}
	incomplete := release(errReleaseIncomplete, "--base", "v1.0.0", "--target", "v1.1.0-rc.1")
	if incomplete.Decision != project.ReleaseIncomplete || incomplete.Base.Commit != previous || incomplete.Target.Commit != candidate ||
		len(incomplete.Missing) != 2 || incomplete.Scope.ChangedFiles != 1 || len(incomplete.Evidence) != 0 {
		t.Fatalf("missing evidence must block approval: %+v", incomplete)
	}

	approveAll()
	approved := release(nil, "--base", "v1.0.0", "--target", "v1.1.0-rc.1", "--report-url", "report.html")
	if approved.Decision != project.ReleaseApproved || approved.Gate.Result != "PASSED" || len(approved.Evidence) != 2 ||
		len(approved.Regressions)+len(approved.Failures)+len(approved.Missing) != 0 {
		t.Fatalf("a fully verified candidate must be approved: %+v", approved)
	}
	for _, evidence := range approved.Evidence {
		if evidence.Revision != candidate || !strings.HasPrefix(evidence.Link, "report.html#evidence-") {
			t.Fatalf("evidence must belong to the candidate and link to the report: %+v", evidence)
		}
	}
	text := ok("release", "verify", "--base", "v1.0.0")
	for _, line := range []string{"Release APPROVED: v1.0.0 (" + previous[:12] + ") -> HEAD (" + candidate[:12] + ")", "Regressions: 0", "Missing evidence: 0", "Gate: PASSED"} {
		if !strings.Contains(text, line) {
			t.Fatalf("missing %q:\n%s", line, text)
		}
	}

	write("behavior.txt", "fail")
	regressed := commit("Broken candidate", "v1.1.0-rc.2")
	approveAll()
	rejected := release(errReleaseRejected, "--base", "v1.0.0", "--target", "v1.1.0-rc.2")
	if rejected.Decision != project.ReleaseRejected || rejected.Target.Commit != regressed || len(rejected.Regressions) != 1 ||
		rejected.Regressions[0].Base == nil || rejected.Regressions[0].Base.Revision != previous ||
		rejected.Regressions[0].Head == nil || rejected.Regressions[0].Head.Revision != regressed || len(rejected.Failures) != 1 {
		t.Fatalf("a regression must reject the candidate: %+v", rejected)
	}

	// Evidence recorded at unrelated revisions, older and newer, passing and failing,
	// automated and manual, does not change the assessment.
	before, _ := vt("release", "verify", "--format", "json", "--base", "v1.0.0", "--target", "v1.1.0-rc.2", "--report-url", "report.html")
	db, err := sql.Open("sqlite", filepath.Join(root, ".veritrellis", "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	for i := range 200 {
		stamp := fmt.Sprintf("20%02d-01-01T00:00:00.000Z", 10+i%80)
		if _, err := db.Exec(`INSERT INTO verification_evidence(criterion_id,revision,selector,profile,plan_hash,environment_hash,command_json,result,duration_ms,recorded_at,evidence_uid)
			SELECT criterion_id,?,selector,profile,plan_hash,environment_hash,command_json,?,1,?,lower(hex(randomblob(16))) FROM verification_evidence LIMIT 1`,
			fmt.Sprintf("%040d", i), []string{"PASSED", "FAILED"}[i%2], stamp); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`INSERT INTO manual_evidence(criterion_id,revision,context_hash,author,description,result,recorded_at,evidence_uid)
			SELECT criterion_id,?,context_hash,'Other','Unrelated',?,?,lower(hex(randomblob(16))) FROM manual_evidence LIMIT 1`,
			fmt.Sprintf("%040d", i), []string{"PASSED", "FAILED"}[i%2], stamp); err != nil {
			t.Fatal(err)
		}
	}
	db.Close()
	after, _ := vt("release", "verify", "--format", "json", "--base", "v1.0.0", "--target", "v1.1.0-rc.2", "--report-url", "report.html")
	withoutTime := regexp.MustCompile(`"evaluated_at":\s*"[^"]*"`)
	if withoutTime.ReplaceAllString(before, "") != withoutTime.ReplaceAllString(after, "") {
		t.Fatalf("unrelated history changed the assessment:\n%s\n%s", before, after)
	}

	policy := filepath.Join(t.TempDir(), "release.toml")
	if err := os.WriteFile(policy, []byte(`[quality_gates]
maximum_regressions = 0

[[exceptions]]
rule = "maximum_regressions"
owner = "release-manager"
reason = "known defect shipped behind a flag"
expires = 2999-01-01T00:00:00Z
`), 0o600); err != nil {
		t.Fatal(err)
	}
	strict := release(errReleaseRejected, "--base", "v1.0.0", "--policy", policy)
	if len(strict.Gate.Rules) != 2 || strict.Gate.Rules[0].Result != "FAILED" || !strict.Gate.Rules[1].Waived {
		t.Fatalf("a waiver covers only its rule, and the default minimum still applies: %+v", strict.Gate)
	}
}
