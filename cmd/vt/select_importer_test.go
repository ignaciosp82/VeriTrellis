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

func TestExplicitImporter(t *testing.T) {
	root := t.TempDir()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	write := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if data, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, data)
		}
	}
	vt := func(args ...string) (string, error) {
		var out bytes.Buffer
		err := run(context.Background(), args, func() (string, error) { return root, nil }, &out)
		return out.String(), err
	}
	ok := func(args ...string) string {
		t.Helper()
		output, err := vt(args...)
		if err != nil {
			t.Fatalf("vt %v: %v\n%s", args, err, output)
		}
		return output
	}
	example := readFile(t, filepath.Join("..", "..", "examples", "spec-kit", "001-preferences", "spec.md"))
	write("spec.md", example)
	write("veritrellis.toml", "[paths]\nspecifications = [\"spec.md\"]\n")
	if scan := ok("scan"); !strings.Contains(scan, "Spec Kit spec.md#FR-001") || !strings.Contains(scan, "Ambiguous format: Spec Kit files also match Spec Kitty") {
		t.Fatalf("automatic recognition changed: %s", scan)
	}
	write("veritrellis.toml", "[paths]\nimporter = \"spec-kitty\"\nspecifications = [\"spec.md\"]\n")
	if scan := ok("scan"); !strings.Contains(scan, "Spec Kitty spec.md#FR-001") || strings.Contains(scan, "Ambiguous") {
		t.Fatalf("the selected parser did not override recognition: %s", scan)
	}

	git("init", "--quiet")
	ok("init")
	if preview := ok("requirements", "import"); !strings.Contains(preview, "add spec.md#FR-001") {
		t.Fatalf("explicit preview: %s", preview)
	}
	write("requirements-copy.md", "### Requirement 1: Example\n\n#### Acceptance Criteria\n\n1. Accept valid data\n")
	write("mapping.yaml", "requirements:\n  - id: requirements-copy.md#1\n    criteria:\n      - id: \"1.1\"\n        tests: [smoke]\n")
	config := fmt.Sprintf(`
[paths]
importer = "kiro"
specifications = ["requirements-copy.md"]
mappings = ["mapping.yaml"]

[security]
execution_mode = "local"
allow_network = true

[profiles.smoke]
selector = "smoke"
command = [%q, "-test.run=^TestVerificationSubprocess$", "--", "pass"]
timeout_seconds = 10
`, filepath.ToSlash(executable))
	write("veritrellis.toml", config)
	git("config", "--local", "core.autocrlf", "false")
	git("add", "spec.md", "requirements-copy.md", "mapping.yaml", "veritrellis.toml")
	git("-c", "user.name=VeriTrellis", "-c", "user.email=vt@example.test", "-c", "commit.gpgsign=false", "commit", "-qm", "Fixture")
	ok("requirements", "import", "--apply")
	preview := ok("verify", "--requirement", "requirements-copy.md#1", "--criterion", "1.1", "--profile", "smoke", "--dry-run")
	if !strings.Contains(preview, "Approval: ") {
		t.Fatalf("importer was not reused during verification: %s", preview)
	}
	database := filepath.Join(root, ".veritrellis", "state.db")
	before := readFile(t, database)
	write("requirements-copy.md", "### Requirement 1: Changed\n\n#### Acceptance Criteria\n\n1. Accept valid data\n")
	write("unrelated.md", "# Incompatible document\n")
	write("veritrellis.toml", strings.Replace(config, `["requirements-copy.md"]`, `["requirements-copy.md", "unrelated.md"]`, 1))
	if _, err := vt("requirements", "import", "--apply"); err == nil ||
		!strings.Contains(err.Error(), `importer "kiro" found no compatible requirements in "unrelated.md"`) {
		t.Fatalf("expected incompatible source diagnostic: %v", err)
	}
	if readFile(t, database) != before {
		t.Fatal("failed explicit import changed the database")
	}
}
