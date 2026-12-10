package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestImportSpecKit(t *testing.T) {
	root := t.TempDir()
	const first = "examples/spec-kit/001-preferences/spec.md"
	const second = "examples/spec-kit/002-notifications/spec.md"
	example := readFile(t, filepath.Join("..", "..", first))
	if err := os.WriteFile(filepath.Join(root, "veritrellis.toml"),
		[]byte("[paths]\nspecifications = [\"examples/spec-kit/*/spec.md\"]\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for path, content := range map[string]string{
		first: example, second: strings.ReplaceAll(example, "preference", "notification setting"),
	} {
		file := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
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
	for _, path := range []string{first, second} {
		if !strings.Contains(scan, "Spec Kit "+path+"#FR-001 ") {
			t.Fatalf("missing source-qualified ID:\n%s", scan)
		}
	}
	vt("init")
	vt("requirements", "import", "--apply")
	for _, path := range []string{first, second} {
		if result := vt("requirement", path+"#FR-001"); !strings.Contains(result, "Source: "+path+":17") {
			t.Fatalf("missing functional requirement origin:\n%s", result)
		}
		if story := vt("requirement", path+"#story-1"); !strings.Contains(story, "Criterion: scenario-1 **Given**") ||
			!strings.Contains(story, path+":11") {
			t.Fatalf("missing story acceptance scenario:\n%s", story)
		}
		if success := vt("requirement", path+"#success-criteria"); !strings.Contains(success, "Criterion: SC-001") {
			t.Fatalf("missing success criterion:\n%s", success)
		}
	}
	if result := vt("requirements", "import", "--apply"); strings.Count(result, "unchanged ") != 6 {
		t.Fatalf("expected unchanged reimport:\n%s", result)
	}
}
