package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// everydayProject is a committed project in a workspace like the ones users have.
type everydayProject struct {
	t    *testing.T
	root string
}

func newEverydayProject(t *testing.T, spec, mapping string) everydayProject {
	t.Helper()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	project := everydayProject{t, t.TempDir()}
	project.write("openspec/specs/auth/spec.md", spec)
	project.write("mapping.yaml", mapping)
	project.write(".gitignore", ".veritrellis/\n")
	project.write("veritrellis.toml", `[paths]
mappings = ["mapping.yaml"]

[security]
execution_mode = "local"
allow_network = true

[profiles.login]
selector = "login"
command = ['`+executable+`', "-test.run=^TestNothingMatches$"]
timeout_seconds = 30
`)
	project.git("init", "--quiet")
	project.commit()
	project.ok("init")
	project.ok("requirements", "import", "--apply")
	return project
}

func (project everydayProject) write(name, content string) {
	project.t.Helper()
	path := filepath.Join(project.root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		project.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		project.t.Fatal(err)
	}
}

func (project everydayProject) git(args ...string) {
	project.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = project.root
	if output, err := cmd.CombinedOutput(); err != nil {
		project.t.Fatalf("git %v: %v\n%s", args, err, output)
	}
}

func (project everydayProject) commit() {
	project.t.Helper()
	project.git("add", "--all")
	project.git("-c", "user.name=VeriTrellis", "-c", "user.email=vt@example.test", "-c", "commit.gpgsign=false", "commit", "-qm", "Fixture")
}

func (project everydayProject) vt(args ...string) (string, error) {
	var output bytes.Buffer
	err := run(project.t.Context(), args, func() (string, error) { return project.root, nil }, &output)
	return output.String(), err
}

func (project everydayProject) ok(args ...string) string {
	project.t.Helper()
	output, err := project.vt(args...)
	if err != nil {
		project.t.Fatalf("vt %v: %v\n%s", args, err, output)
	}
	return output
}

func (project everydayProject) verifyAll() {
	project.t.Helper()
	_, approval, _ := strings.Cut(project.ok("verify", "--all", "--dry-run"), "Approval: ")
	project.ok("verify", "--all", "--approve", strings.TrimSpace(approval))
}

const loginSpec = "### Requirement: Login\n\n#### Scenario: Valid password\n"

func TestMappingsWithoutIDs(t *testing.T) {
	const mapping = "requirements:\n  - id: openspec/specs/auth/spec.md#Login\n    criteria:\n      - id: Valid password\n        tests: [login]\n"
	author := newEverydayProject(t, "## Requirements\n\n"+loginSpec, mapping)
	details := author.ok("requirement", "local:1")
	for _, want := range []string{"ID in mapping files: openspec/specs/auth/spec.md#Login\n", "ID in mapping files: Valid password\n", "Mapped test: login"} {
		if !strings.Contains(details, want) {
			t.Fatalf("missing %q in\n%s", want, details)
		}
	}

	// A requirement added above shifts the row numbers of every new database.
	spec := "## Requirements\n\n### Requirement: Delete account\n\n#### Scenario: Confirmed\n\n" + loginSpec
	author.write("openspec/specs/auth/spec.md", spec)
	author.commit()
	author.ok("requirements", "import", "--apply")
	clone := newEverydayProject(t, spec, mapping)
	for name, project := range map[string]everydayProject{"author": author, "clone": clone} {
		project.verifyAll()
		status := project.ok("status")
		login, deletion := strings.Index(status, " Login\n"), strings.Index(status, " Delete account\n")
		if login < 0 || deletion < 0 || strings.Count(status, "\nVERIFIED ") != 1 ||
			!strings.Contains(status[strings.LastIndex(status[:login], "\n"):login], "\nVERIFIED ") {
			t.Fatalf("%s: only the login should be verified:\n%s", name, status)
		}
	}

	for _, ids := range [][2]string{{"local:1", "Valid password"}, {"openspec/specs/auth/spec.md#Login", "local:1"}} {
		clone.write("mapping.yaml", "requirements:\n  - id: "+ids[0]+"\n    criteria:\n      - id: "+ids[1]+"\n        tests: [login]\n")
		if _, err := clone.vt("status"); err == nil || !strings.Contains(err.Error(), `"local:1"`) || !strings.Contains(err.Error(), "changes from one database to another") {
			t.Fatalf("expected a database row number to be rejected, got %v", err)
		}
	}
}

func TestWorktreeAgreesWithGit(t *testing.T) {
	project := newEverydayProject(t, "## Requirements\n\n"+loginSpec, "requirements: []\n")
	settings := t.TempDir()
	ignored := filepath.Join(settings, "ignore")
	if err := os.WriteFile(ignored, []byte(".DS_Store\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	global := filepath.Join(settings, "config")
	t.Setenv("GIT_CONFIG_GLOBAL", global)
	project.git("config", "--global", "core.excludesFile", filepath.ToSlash(ignored))
	project.git("config", "--global", "core.autocrlf", "true")
	project.write(".DS_Store", "finder")
	project.write("mapping.yaml", "requirements: []\r\n")
	project.git("add", "mapping.yaml")
	project.git("diff", "--cached", "--quiet")
	// A new date makes Git compare the content again.
	later := time.Now().Add(time.Minute)
	if err := os.Chtimes(filepath.Join(project.root, "mapping.yaml"), later, later); err != nil {
		t.Fatal(err)
	}
	if status := project.ok("status"); strings.Contains(status, "Verification context unavailable") {
		t.Fatalf("vt disagrees with git status:\n%s", status)
	}

	// The settings of the repository still win.
	project.git("config", "core.excludesFile", filepath.ToSlash(filepath.Join(settings, "none")))
	project.write("report one.log", "")
	_, err := project.vt("verify", "--all", "--dry-run")
	if err == nil || !strings.Contains(err.Error(), "clean Git worktree; commit or ignore .DS_Store (untracked), report one.log (untracked)") {
		t.Fatalf("expected the files that block verification, got %v", err)
	}
}

func TestShallowCloneExplainsMissingBase(t *testing.T) {
	project := newEverydayProject(t, "## Requirements\n\n"+loginSpec, "requirements: []\n")
	project.write("other.txt", "")
	project.commit()
	clone := everydayProject{t, filepath.Join(t.TempDir(), "clone")}
	project.git("clone", "--quiet", "--depth=1", "file://"+filepath.ToSlash(filepath.Join("/", project.root)), clone.root)
	clone.ok("init")
	clone.ok("requirements", "import", "--apply")
	if _, err := clone.vt("diff", "--base", "HEAD~1"); err == nil || !strings.Contains(err.Error(), "shallow clone") {
		t.Fatalf("expected advice for a shallow clone, got %v", err)
	}
}

func TestInitInEverydayDirectories(t *testing.T) {
	root := filepath.Join(t.TempDir(), "100% #1")
	if runtime.GOOS != "windows" {
		root += "?"
	}
	project := everydayProject{t, root}
	project.write("veritrellis.toml", "\ufeff[project]\nname = \"Edited on Windows\"\n")
	project.write("data/private", "")
	if err := os.Chmod(filepath.Join(root, "data"), 0); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(filepath.Join(root, "data"), 0o700)
	if output := project.ok("init"); !strings.Contains(output, "Edited on Windows") {
		t.Fatalf("unexpected initialization:\n%s", output)
	}
	if _, err := os.Stat(filepath.Join(root, ".veritrellis", "state.db")); err != nil {
		t.Fatal(err)
	}
	project.ok("status")
}
