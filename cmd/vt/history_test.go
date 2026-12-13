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

	"veritrellis/internal/project"
)

func TestVerificationHistory(t *testing.T) {
	root := t.TempDir()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	writeFixture := func(name, contents string) {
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
	commit := func(message string) string {
		t.Helper()
		git("add", "behavior.txt")
		git("-c", "user.name=VeriTrellis", "-c", "user.email=vt@example.test", "-c", "commit.gpgsign=false", "commit", "-qm", message)
		return git("rev-parse", "HEAD")
	}

	writeFixture("openspec/specs/example/spec.md", `## Requirements

### Requirement: REQ-001 Example

#### Scenario: SC-001 Automated

#### Scenario: SC-002 Manual
`)
	writeFixture("mapping.yaml", `requirements:
  - id: REQ-001
    criteria:
      - id: SC-001
        tests: [behavior]
      - id: SC-002
        manual: true
`)
	writeFixture("veritrellis.toml", fmt.Sprintf(`
[paths]
mappings = ["mapping.yaml"]

[security]
execution_mode = "local"
allow_network = true

[profiles.example]
selector = "behavior"
command = [%q, "-test.run=^TestVerificationSubprocess$", "--", "from-file"]
timeout_seconds = 10
`, filepath.ToSlash(executable)))
	writeFixture("behavior.txt", "pass")
	git("init", "--quiet")
	git("config", "--local", "core.autocrlf", "false")
	git("add", "openspec", "mapping.yaml", "veritrellis.toml")
	baseline := commit("Initial passing behavior")
	ok("init")
	ok("requirements", "import", "--apply")

	getHistory := func() project.RequirementHistory {
		t.Helper()
		output := ok("history", "--format", "json", "REQ-001")
		var history project.RequirementHistory
		if err := json.Unmarshal([]byte(output), &history); err != nil || history.Requirement != "REQ-001" {
			t.Fatalf("unexpected history: %v\n%s", err, output)
		}
		return history
	}
	if entries := getHistory().Entries; entries == nil || len(entries) != 0 {
		t.Fatalf("expected an empty array, got %#v", entries)
	}
	if output := ok("history", "REQ-001"); !strings.Contains(output, "No verification evidence recorded.") {
		t.Fatal(output)
	}
	if _, err := vt("history", "unknown"); err == nil || !strings.Contains(err.Error(), "unknown requirement") {
		t.Fatalf("expected unknown requirement error, got %v", err)
	}

	verify := func(expected string) {
		t.Helper()
		args := []string{"verify", "--requirement", "REQ-001", "--criterion", "SC-001", "--profile", "example"}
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
	review := func(result string) {
		t.Helper()
		ok("evidence", "add-manual", "--requirement", "REQ-001", "--criterion", "SC-002", "--author", "Reviewer",
			"--result", result, "--description", "Reviewed the implementation")
	}
	verify("PASSED")
	review("passed")
	writeFixture("behavior.txt", "fail")
	regression := commit("Introduce regression")
	verify("FAILED")
	verify("FAILED")
	review("failed")
	writeFixture("behavior.txt", "pass")
	recovery := commit("Recover behavior")
	verify("PASSED")

	// History uses the persisted evidence on a dirty worktree with no mapping file.
	if err := os.Remove(filepath.Join(root, "mapping.yaml")); err != nil {
		t.Fatal(err)
	}
	database := filepath.Join(root, ".veritrellis", "state.db")
	before := readFile(t, database)
	var automated, manual []string
	var lastTimestamp string
	for _, entry := range getHistory().Entries {
		if entry.ID < 1 || entry.Recorded == "" || entry.Recorded < lastTimestamp {
			t.Fatalf("evidence ID or order is invalid: %+v", entry)
		}
		lastTimestamp = entry.Recorded
		outcome := entry.Revision + "/" + entry.PreviousResult + "/" + entry.Result
		switch entry.Kind {
		case "automated":
			if entry.Criterion != "SC-001" || entry.Profile != "example" || entry.Selector != "behavior" {
				t.Fatalf("unexpected check identity: %+v", entry)
			}
			automated = append(automated, outcome)
		case "manual":
			if entry.Criterion != "SC-002" || entry.Author != "Reviewer" {
				t.Fatalf("unexpected review identity: %+v", entry)
			}
			manual = append(manual, outcome)
		default:
			t.Fatalf("unexpected evidence kind: %+v", entry)
		}
	}
	if expected := []string{baseline + "//PASSED", regression + "/PASSED/FAILED", regression + "/FAILED/FAILED", recovery + "/FAILED/PASSED"}; !reflect.DeepEqual(automated, expected) {
		t.Fatalf("unexpected automated history: %v", automated)
	}
	if expected := []string{baseline + "//PASSED", regression + "/PASSED/FAILED"}; !reflect.DeepEqual(manual, expected) {
		t.Fatalf("unexpected manual history: %v", manual)
	}
	output := ok("history", "REQ-001")
	for _, detail := range []string{regression, recovery, "automated #4", "manual #2", `profile="example"`, `selector="behavior"`, `reviewer="Reviewer"`, "PASSED (previous: FAILED)"} {
		if !strings.Contains(output, detail) {
			t.Fatalf("text history missing %q:\n%s", detail, output)
		}
	}
	if before != readFile(t, database) {
		t.Fatal("history changed the evidence database")
	}
}
