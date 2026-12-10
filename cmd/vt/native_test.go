package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestImportNativeFormat(t *testing.T) {
	root := t.TempDir()
	write := func(name, data string) {
		t.Helper()
		file := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	runVT := func(args ...string) (string, error) {
		t.Helper()
		var output bytes.Buffer
		err := run(context.Background(), args, func() (string, error) { return root, nil }, &output)
		return output.String(), err
	}
	ok := func(args ...string) string {
		t.Helper()
		out, err := runVT(args...)
		if err != nil {
			t.Fatalf("vt %v: %v\n%s", args, err, out)
		}
		return out
	}
	const source = "examples/requirements.vt.yaml"
	const invalid = "specs/invalid.vt.yml"
	document := readFile(t, filepath.Join("..", "..", source))
	write("veritrellis.toml", "[paths]\nspecifications = [\"examples/**/*.yaml\", \"specs/**/*.yml\"]\n")
	write("examples/other.yaml", "requirements: [not-a-native-document]\n")
	write(source, document)

	if scan := ok("scan"); !strings.Contains(scan, "VeriTrellis YAML REQ-PREFERENCES Save display preferences ("+source+":4)") ||
		!strings.Contains(scan, "Scenario: AC-RESTORE-PREFERENCE Restore the saved display preference ("+source+":8)") ||
		strings.Contains(scan, "other.yaml") {
		t.Fatalf("unexpected scan:\n%s", scan)
	}
	ok("init")
	if preview := ok("requirements", "import"); !strings.Contains(preview, "add REQ-PREFERENCES") {
		t.Fatalf("missing preview:\n%s", preview)
	}
	if _, err := runVT("requirement", "REQ-PREFERENCES"); err == nil {
		t.Fatal("preview should not create a requirement")
	}
	ok("requirements", "import", "--apply")
	if details := ok("requirement", "REQ-PREFERENCES"); !strings.Contains(details, "Source: "+source+":4") ||
		!strings.Contains(details, "Keep the selected display preference across sessions.") ||
		!strings.Contains(details, "Criterion: AC-RESTORE-PREFERENCE Restore the saved display preference ("+source+":8)") ||
		!strings.Contains(details, "Reopening the application shows the previously saved preference.") {
		t.Fatalf("missing imported fields or source location:\n%s", details)
	}
	if got := readFile(t, filepath.Join(root, source)); got != document {
		t.Fatal("import changed the source file")
	}
	if out := ok("requirements", "import", "--apply"); !strings.Contains(out, "unchanged REQ-PREFERENCES") {
		t.Fatalf("expected unchanged reimport:\n%s", out)
	}
	write(source, strings.Replace(document, "Save display preferences", "Updated title", 1))
	for _, tt := range []struct {
		name, input, diagnostic string
	}{
		{"unsupported version", strings.Replace(document, "schema_version: 1", "schema_version: 2", 1), `unsupported schema_version "2"`},
		{"duplicate key", strings.Replace(document, "schema_version: 1", "schema_version: 1\nschema_version: 1", 1), `duplicate field "schema_version"`},
		{"unknown key", strings.Replace(document, "requirements:", "unexpected: true\nrequirements:", 1), `unknown field "unexpected"`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			write(invalid, tt.input)
			if _, err := runVT("requirements", "import", "--apply"); err == nil ||
				!strings.Contains(err.Error(), invalid+":") || !strings.Contains(err.Error(), tt.diagnostic) {
				t.Fatalf("expected native input validation error, got %v", err)
			}
		})
	}
	write(invalid, document)
	if out, err := runVT("requirements", "import", "--apply"); err == nil || !strings.Contains(out, "conflict REQ-PREFERENCES") {
		t.Fatalf("expected conflicting ID to block the import: %v\n%s", err, out)
	}
	if details := ok("requirement", "REQ-PREFERENCES"); strings.Contains(details, "Updated title") {
		t.Fatalf("invalid input should not partially apply other changes:\n%s", details)
	}
}
