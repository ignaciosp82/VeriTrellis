package project

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestReadOnlyStatusToken checks that the token stays equal while nothing status reads
// changes, and changes with new evidence on the same commit, a reimport, a new commit
// and a configuration edit. A dirty worktree gives no token.
func TestReadOnlyStatusToken(t *testing.T) {
	ctx := context.Background()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if data, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, data)
		}
	}
	write := func(name, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	commit := func() {
		t.Helper()
		git("add", "-A")
		git("-c", "user.name=VeriTrellis", "-c", "user.email=vt@example.test", "-c", "commit.gpgsign=false", "commit", "-qm", "change")
	}
	token := func() string {
		t.Helper()
		value, err := ReadOnlyStatusToken(ctx, root)
		if err != nil {
			t.Fatal(err)
		}
		return value
	}
	git("init", "--quiet")
	if _, err := Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	config, err := os.ReadFile(filepath.Join(root, ConfigFile))
	if err != nil {
		t.Fatal(err)
	}
	write(ConfigFile, string(config)+`
[paths]
importer = "native"
specifications = ["requirements.vt.yaml"]
mappings = ["test-mappings.yaml"]
`)
	requirements := `format: veritrellis
schema_version: 1
requirements:
  - id: REQ-001
    title: Review
    description: Reviewed by hand.
    criteria:
      - id: AC-001
        title: Looks right
        description: A reviewer checks it.
`
	write("requirements.vt.yaml", requirements)
	write("test-mappings.yaml", "requirements:\n  - id: REQ-001\n    criteria:\n      - id: AC-001\n        manual: true\n")
	write(".gitignore", ".veritrellis/\n")
	commit()
	if err := ImportRequirements(ctx, root, true, func([]ImportEntry) error { return nil }); err != nil {
		t.Fatal(err)
	}

	first := token()
	if first == "" || token() != first {
		t.Fatal("the token is not stable on an unchanged clean worktree")
	}
	if _, err := AddManualEvidence(ctx, root, ManualReview{"REQ-001", "AC-001", "qa", "checked", "passed"}); err != nil {
		t.Fatal(err)
	}
	afterReview := token()
	if afterReview == first {
		t.Fatal("new evidence on the same commit kept the token")
	}

	write("requirements.vt.yaml", requirements[:len(requirements)-1]+" Again.\n")
	if token() != "" {
		t.Fatal("a dirty worktree has a token")
	}
	commit()
	newCommit := token()
	if newCommit == "" || newCommit == afterReview {
		t.Fatal("a new commit kept the token")
	}
	if err := ImportRequirements(ctx, root, true, func([]ImportEntry) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if token() == newCommit {
		t.Fatal("a reimport that changed a criterion kept the token")
	}

	reimported := token()
	config, _ = os.ReadFile(filepath.Join(root, ConfigFile))
	write(ConfigFile, string(config)+"\n# comment\n")
	commit()
	if token() == reimported {
		t.Fatal("a configuration change kept the token")
	}
}
