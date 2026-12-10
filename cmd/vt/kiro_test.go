package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestImportKiro(t *testing.T) {
	root := t.TempDir()
	const feature = ".kiro/specs/saved-views/requirements.md"
	const bugfix = ".kiro/specs/empty-view/bugfix.md"
	for name, content := range map[string]string{
		feature:            readFile(t, filepath.Join("..", "..", "examples", "kiro", feature)),
		bugfix:             readFile(t, filepath.Join("..", "..", "examples", "kiro", bugfix)),
		"veritrellis.toml": "[paths]\nspecifications = [\".kiro/specs/*/*.md\"]\n",
	} {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	vt := func(args ...string) string {
		t.Helper()
		var output bytes.Buffer
		if err := run(context.Background(), args, func() (string, error) { return root, nil }, &output); err != nil {
			t.Fatalf("vt %v: %v\n%s", args, err, output.String())
		}
		return output.String()
	}
	scan := vt("scan")
	for _, id := range []string{feature + "#1", bugfix + "#expected", bugfix + "#unchanged"} {
		if !strings.Contains(scan, "Kiro "+id+" ") {
			t.Fatalf("Kiro requirement missing from scan:\n%s", scan)
		}
	}
	if strings.Contains(scan, "blank screen") || strings.Contains(scan, "Current Behavior") {
		t.Fatalf("the defect appeared in conformity criteria:\n%s", scan)
	}
	vt("init")
	vt("requirements", "import", "--apply")
	for id, expected := range map[string][]string{
		feature + "#1":        {"Source: " + feature + ":5", "Criterion: 1.1 WHEN a reader", "Criterion: 1.2 WHEN there is no saved view", feature + ":12"},
		bugfix + "#expected":  {"Criterion: 2.1 WHEN an empty view", bugfix + ":11"},
		bugfix + "#unchanged": {"Criterion: 3.1 WHEN a populated view", bugfix + ":15"},
	} {
		details := vt("requirement", id)
		for _, snippet := range expected {
			if !strings.Contains(details, snippet) {
				t.Fatalf("missing content for %s (%s):\n%s", id, snippet, details)
			}
		}
	}
	if output := vt("requirements", "import", "--apply"); strings.Count("\n"+output, "\nunchanged ") != 3 {
		t.Fatalf("expected unchanged reimport:\n%s", output)
	}
}
