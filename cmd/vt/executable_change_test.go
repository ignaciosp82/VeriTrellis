package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestExecutableChangeAfterApproval(t *testing.T) {
	root := t.TempDir()
	tool := filepath.Join(t.TempDir(), "tool.exe")
	files := map[string]string{
		"openspec/specs/example/spec.md": "## Requirements\n\n### Requirement: REQ-001 Example\n\n#### Scenario: SC-001 First\n\n#### Scenario: SC-002 Second\n",
		"mapping.yaml":                   "requirements:\n  - id: REQ-001\n    criteria:\n      - id: SC-001\n        tests: [one]\n      - id: SC-002\n        tests: [two]\n",
		"veritrellis.toml": "[paths]\nmappings = [\"mapping.yaml\"]\n\n[security]\nexecution_mode = \"local\"\nallow_network = true\n\n" +
			"[profiles.one]\nselector = \"one\"\ncommand = ['" + tool + "', \"one\"]\ntimeout_seconds = 10\n\n[profiles.two]\nselector = \"two\"\ncommand = ['" + tool + "', \"two\"]\ntimeout_seconds = 10\n",
		".gitignore": ".veritrellis/\n",
	}
	for name, content := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(tool, []byte("first"), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"init", "-q"}, {"add", "."},
		{"-c", "user.name=test", "-c", "user.email=test@example.test", "-c", "commit.gpgsign=false", "commit", "-qm", "Fixture"}} {
		command := exec.Command("git", args...)
		command.Dir = root
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, output)
		}
	}
	vt := func(args ...string) (string, error) {
		var output bytes.Buffer
		err := run(context.Background(), args, func() (string, error) { return root, nil }, &output)
		return output.String(), err
	}
	for _, args := range [][]string{{"init"}, {"requirements", "import", "--apply"}} {
		if output, err := vt(args...); err != nil {
			t.Fatalf("vt %v: %v\n%s", args, err, output)
		}
	}
	plan, err := vt("verify", "--all", "--dry-run", "--format", "json")
	if err != nil {
		t.Fatal(err)
	}
	var batch struct {
		Approval string `json:"approval"`
	}
	if err := json.Unmarshal([]byte(plan), &batch); err != nil || batch.Approval == "" {
		t.Fatalf("no approval: %v\n%s", err, plan)
	}
	if err := os.WriteFile(tool, []byte("second"), 0o700); err != nil {
		t.Fatal(err)
	}
	if output, err := vt("verify", "--all", "--approve", batch.Approval); err == nil || !strings.Contains(err.Error(), "BLOCKED") || strings.Contains(output, "Result:") {
		t.Fatalf("a changed executable must block the approved run: %v\n%s", err, output)
	}
}
