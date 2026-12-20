package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"veritrellis/internal/project"
)

// TestFlakyChecks replays scripted outcomes of real approved runs: a stable
// check, a mixed check, a timeout-only check and a check whose execution
// context changes between attempts on the same revision.
func TestFlakyChecks(t *testing.T) {
	root := t.TempDir()
	scripts := t.TempDir()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	write := func(name, contents string) {
		t.Helper()
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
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
	// script queues outcomes for the next runs of one profile.
	script := func(profile string, outcomes ...string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(scripts, profile), []byte(strings.Join(outcomes, "\n")), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	verify := func(criterion, profile, expected string) {
		t.Helper()
		args := []string{"verify", "--requirement", "REQ-001", "--criterion", criterion, "--profile", profile}
		preview := ok(append(args, "--dry-run")...)
		_, approval, found := strings.Cut(preview, "Approval: ")
		if !found {
			t.Fatal(preview)
		}
		output, err := vt(append(args, "--approve", strings.TrimSpace(approval))...)
		if (err == nil) != (expected == "PASSED") || !strings.Contains(output, "Result: "+expected) {
			t.Fatalf("wanted %s, got %v\n%s", expected, err, output)
		}
	}
	quality := func(args ...string) project.TestQuality {
		t.Helper()
		output := ok(append([]string{"history", "--flaky", "--format", "json"}, args...)...)
		var result project.TestQuality
		if err := json.Unmarshal([]byte(output), &result); err != nil {
			t.Fatalf("%v\n%s", err, output)
		}
		return result
	}
	find := func(result project.TestQuality, criterion string) []project.QualityCheck {
		var found []project.QualityCheck
		for _, check := range result.Checks {
			if check.Criterion == criterion {
				found = append(found, check)
			}
		}
		return found
	}

	config := `
[paths]
mappings = ["mapping.yaml"]

[security]
execution_mode = "local"
allow_network = true

[quality]
minimum_attempts = %d
`
	profiles := ""
	for _, name := range []string{"stable", "mixed", "timeouts", "split"} {
		timeout := 10
		if name == "timeouts" {
			timeout = 1
		}
		profiles += fmt.Sprintf("\n[profiles.%s]\nselector = %q\ncommand = [%q, \"-test.run=^TestVerificationSubprocess$\", \"--\", \"sequence\", %q]\ntimeout_seconds = %d\n",
			name, name, filepath.ToSlash(executable), filepath.ToSlash(filepath.Join(scripts, name)), timeout)
	}
	write("openspec/specs/example/spec.md", "## Requirements\n\n### Requirement: REQ-001 Example\n\n"+
		"#### Scenario: SC-001 Stable\n\n#### Scenario: SC-002 Mixed\n\n#### Scenario: SC-003 Timeouts\n\n#### Scenario: SC-004 Split\n")
	write("mapping.yaml", "requirements:\n  - id: REQ-001\n    criteria:\n"+
		"      - id: SC-001\n        tests: [stable]\n      - id: SC-002\n        tests: [mixed]\n"+
		"      - id: SC-003\n        tests: [timeouts]\n      - id: SC-004\n        tests: [split]\n")
	write("veritrellis.toml", fmt.Sprintf(config, 1)+profiles)
	git("init", "--quiet")
	git("config", "--local", "core.autocrlf", "false")
	git("add", ".")
	git("-c", "user.name=VeriTrellis", "-c", "user.email=vt@example.test", "-c", "commit.gpgsign=false", "commit", "-qm", "Fixture")
	if _, err := vt("init"); err == nil || !strings.Contains(err.Error(), "quality.minimum_attempts must be between 2 and 1000") {
		t.Fatalf("a minimum of one attempt must be rejected, got %v", err)
	}
	write("veritrellis.toml", fmt.Sprintf(config, 3)+profiles)
	git("-c", "user.name=VeriTrellis", "-c", "user.email=vt@example.test", "-c", "commit.gpgsign=false", "commit", "-qam", "Minimum of three")
	revision := git("rev-parse", "HEAD")
	ok("init")
	ok("requirements", "import", "--apply")

	empty := quality()
	if empty.MinimumAttempts != 3 || len(empty.Checks) != 0 || empty.Counts[project.QualityFlaky] != 0 {
		t.Fatalf("no evidence should give an empty analysis: %+v", empty)
	}

	script("stable", "pass", "pass", "pass")
	for range 3 {
		verify("SC-001", "stable", "PASSED")
	}
	script("mixed", "pass", "fail", "pass")
	verify("SC-002", "mixed", "PASSED")
	verify("SC-002", "mixed", "FAILED")

	// EVD-010-02: a mixed sequence below the minimum is unconfirmed, not flaky.
	early := quality()
	if mixed := find(early, "SC-002"); len(mixed) != 1 || mixed[0].Status != project.QualityUnconfirmed || mixed[0].Decisive() != 2 {
		t.Fatalf("two mixed attempts should be unconfirmed: %+v", early)
	}
	if len(find(early, "SC-001")) != 0 || early.Counts[project.QualityConsistent] != 1 {
		t.Fatalf("a stable check is counted but not listed: %+v", early)
	}

	// EVD-010-01: the third attempt reaches the minimum and flags the check with its evidence.
	verify("SC-002", "mixed", "PASSED")
	script("timeouts", "hang", "hang", "hang")
	for range 3 {
		verify("SC-003", "timeouts", "TIMEOUT")
	}

	// EVD-010-04: a changed environment starts a new execution context.
	script("split", "pass", "pass", "fail", "fail")
	verify("SC-004", "split", "PASSED")
	verify("SC-004", "split", "PASSED")
	t.Setenv("HOME", t.TempDir())
	verify("SC-004", "split", "FAILED")
	verify("SC-004", "split", "FAILED")

	result := quality()
	mixed := find(result, "SC-002")
	if len(mixed) != 1 || mixed[0].Status != project.QualityFlaky || mixed[0].Passed != 2 || mixed[0].Failed != 1 ||
		mixed[0].Revision != revision || mixed[0].Profile != "mixed" || mixed[0].Selector != "mixed" || mixed[0].Contexts != 1 {
		t.Fatalf("the mixed check should be flaky: %+v", result)
	}
	results := []string{}
	for _, attempt := range mixed[0].Evidence {
		results = append(results, attempt.Result)
	}
	if !reflect.DeepEqual(results, []string{"PASSED", "FAILED", "PASSED"}) {
		t.Fatalf("the flag should link every attempt in order: %+v", mixed[0].Evidence)
	}
	history := ok("history", "--format", "json", "REQ-001")
	for _, attempt := range mixed[0].Evidence {
		if !strings.Contains(history, fmt.Sprintf(`"evidence_id": %d,`, attempt.ID)) {
			t.Fatalf("evidence %d is not in the requirement history\n%s", attempt.ID, history)
		}
	}

	// EVD-010-03: timeouts are execution errors, not failures.
	timeouts := find(result, "SC-003")
	if len(timeouts) != 1 || timeouts[0].Status != project.QualityNoOutcome || timeouts[0].Timeouts != 3 || timeouts[0].Failed != 0 {
		t.Fatalf("timeouts should be listed without an outcome: %+v", result)
	}
	if len(find(result, "SC-004")) != 0 {
		t.Fatalf("checks split by context must not be flagged: %+v", result)
	}
	want := map[string]int{project.QualityFlaky: 1, project.QualityUnconfirmed: 0, project.QualityNoOutcome: 1, project.QualityConsistent: 3}
	if !reflect.DeepEqual(result.Counts, want) {
		t.Fatalf("counts: got %v, want %v", result.Counts, want)
	}
	all := quality("--all")
	split := find(all, "SC-004")
	if len(split) != 2 || split[0].Context == split[1].Context || split[0].Contexts != 2 ||
		split[0].Passed != 2 || split[1].Failed != 2 || split[0].Status != project.QualityConsistent || split[1].Status != project.QualityConsistent {
		t.Fatalf("a context change should split the observations: %+v", split)
	}
	if len(all.Checks) != 5 || !reflect.DeepEqual(all.Counts, want) {
		t.Fatalf("--all should list every group: %+v", all)
	}

	text := ok("history", "--flaky")
	for _, line := range []string{
		"Test quality across 5 checks by revision and execution context (mixed results are flaky from 3 passing or failing attempts)",
		fmt.Sprintf("FLAKY        REQ-001 / SC-002 [mixed] at %s  2 passed, 1 failed  evidence %d PASSED, %d FAILED, %d PASSED",
			revision[:9], mixed[0].Evidence[0].ID, mixed[0].Evidence[1].ID, mixed[0].Evidence[2].ID),
		"Execution errors, not counted as passes or failures:",
		fmt.Sprintf("  REQ-001 / SC-003 [timeouts] at %s  3 timeouts of 3 attempts  evidence", revision[:9]),
		"Summary: 1 flaky, 0 unconfirmed, 1 without outcome, 3 consistent.",
	} {
		if !strings.Contains(text, line) {
			t.Fatalf("missing %q in\n%s", line, text)
		}
	}
	if strings.Contains(text, "SC-004") || strings.Contains(text, "SC-001") {
		t.Fatalf("consistent checks should only be counted\n%s", text)
	}
	if text := ok("history", "--flaky", "--all"); !strings.Contains(text, "CONSISTENT   REQ-001 / SC-004 [split] at "+revision[:9]+" in context ") {
		t.Fatalf("--all should list split contexts\n%s", text)
	}
	for _, args := range [][]string{{"history", "--all"}, {"history", "--flaky", "--trend"}, {"history", "--flaky", "REQ-001"}, {"history", "--flaky", "--limit", "2"}} {
		if _, err := vt(args...); err == nil {
			t.Fatalf("vt %v should be rejected", args)
		}
	}

	// MCP-005-01: the MCP tool returns the default analysis and leaves the database untouched.
	database := filepath.Join(root, ".veritrellis", "state.db")
	before := readFile(t, database)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	client := mcp.NewClient(&mcp.Implementation{Name: "vt-flaky-test", Version: "1"}, nil)
	command := exec.Command(executable, "-test.run=^TestMCPServerSubprocess$", "--", root)
	command.Dir = filepath.Dir(root)
	session, err := client.Connect(ctx, &mcp.CommandTransport{Command: command}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	call, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "get_flaky_checks", Arguments: map[string]any{}})
	if err != nil || call.IsError {
		t.Fatalf("get_flaky_checks: %v %+v", err, call)
	}
	data, err := json.Marshal(call.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	var served project.TestQuality
	if err := json.Unmarshal(data, &served); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(served, result) {
		t.Fatalf("MCP result differs from the CLI:\n%+v\n%+v", served, result)
	}
	if before != readFile(t, database) {
		t.Fatal("get_flaky_checks changed the database")
	}
}
