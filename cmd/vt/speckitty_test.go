package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestImportSpecKitty(t *testing.T) {
	root := t.TempDir()
	const numbered = "kitty-specs/002-export/spec.md"
	const legacy = "kitty-specs/001-preferences/spec.md"
	const current = "kitty-specs/003-share/spec.md"
	for name, content := range map[string]string{
		numbered:           readFile(t, filepath.Join("..", "..", "examples", "spec-kitty", numbered)),
		legacy:             readFile(t, filepath.Join("..", "..", "examples", "spec-kit", "001-preferences", "spec.md")),
		current:            readFile(t, filepath.Join("..", "..", "examples", "spec-kitty", current)),
		"veritrellis.toml": "[paths]\nspecifications = [\"kitty-specs/*/spec.md\"]\n",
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
	for _, path := range []string{numbered, legacy, current} {
		if !strings.Contains(scan, "Spec Kitty "+path+"#FR-001 ") {
			t.Fatalf("Spec Kitty requirement missing from scan:\n%s", scan)
		}
	}
	vt("init")
	vt("requirements", "import", "--apply")
	for id, expected := range map[string]string{
		numbered + "#FR-001":          "Source: " + numbered + ":13",
		numbered + "#NFR-001":         "Keep the interface responsive.",
		numbered + "#C-001":           "Preserve the saved view after export.",
		numbered + "#scenarios":       "Criterion: scenario-4.1 Scenario A",
		legacy + "#FR-001":            "Source: " + legacy + ":17",
		legacy + "#story-1":           "Criterion: scenario-1 **Given**",
		current + "#story-1":          "Criterion: scenario-2 **Given** a shared link",
		current + "#FR-001":           "User Story: As a reader, I want to copy a link",
		current + "#NFR-001":          "Requirement: A shared link opens the view within one second.",
		current + "#C-001":            "Links never embed the view contents.",
		current + "#success-criteria": "Criterion: SC-002 Readers share a view",
	} {
		if details := vt("requirement", id); !strings.Contains(details, expected) {
			t.Fatalf("missing content for %s:\n%s", id, details)
		}
	}
	if details := vt("requirement", numbered+"#scenarios"); !strings.Contains(details, "file contains the selected view.") {
		t.Fatalf("missing named scenario body:\n%s", details)
	}
	for _, args := range [][]string{
		{"requirement", numbered + "#NFR-001"},
		{"report", "--format", "json"},
		{"report", "--format", "markdown"},
		{"report", "--format", "html"},
	} {
		details := vt(args...)
		if !strings.Contains(details, "Threshold: Export runs in the background.") || !strings.Contains(details, "Status: Required") {
			t.Fatalf("missing table fields in %v", args)
		}
	}
	if output := vt("requirements", "import", "--apply"); strings.Count(output, "unchanged ") != 12 {
		t.Fatalf("expected unchanged reimport:\n%s", output)
	}
}
