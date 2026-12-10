package main

import (
	"bytes"
	"context"
	"database/sql"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestInitGitProject(t *testing.T) {
	root := t.TempDir()
	if output, err := exec.Command("git", "init", "--quiet", root).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, output)
	}
	fixtures := map[string]string{
		"main.go":    "package main\n",
		"spec.md":    "# Requirements\n",
		"pytest.ini": "[pytest]\n",
	}
	for name, content := range fixtures {
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	var out bytes.Buffer
	initialize := func() {
		t.Helper()
		if err := run(context.Background(), []string{"init"}, func() (string, error) { return root, nil }, &out); err != nil {
			t.Fatal(err)
		}
	}
	initialize()
	for _, line := range []string{"Git: " + root, "Specification: spec.md", "Test framework: pytest"} {
		if !strings.Contains(out.String(), line) {
			t.Errorf("missing %q in output:\n%s", line, out.String())
		}
	}
	for name, want := range fixtures {
		if got := readFile(t, filepath.Join(root, name)); got != want {
			t.Errorf("%s changed: %q", name, got)
		}
	}

	configPath := filepath.Join(root, "veritrellis.toml")
	config := readFile(t, configPath) + "\n# Custom settings\n"
	if err := os.WriteFile(configPath, []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", filepath.Join(root, ".veritrellis", "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	readProject := func() (string, string) {
		t.Helper()
		var name, initialized string
		if err := db.QueryRow("SELECT name, initialized_at FROM project WHERE id = 1").Scan(&name, &initialized); err != nil {
			t.Fatal(err)
		}
		return name, initialized
	}
	name, initialized := readProject()
	initialize()
	if gotName, gotTime := readProject(); gotName != name || gotTime != initialized {
		t.Fatal("reinitialization changed stored project identity")
	}
	if got := readFile(t, configPath); got != config {
		t.Fatalf("reinitialization modified configuration: %q", got)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
