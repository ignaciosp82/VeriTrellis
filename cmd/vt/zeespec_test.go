package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestImportZeeSpec(t *testing.T) {
	root := t.TempDir()
	const what = ".spec/what.md"
	const why = ".spec/why.md"
	const export = "AGENTS.md"
	for name, content := range map[string]string{
		what:               readFile(t, filepath.Join("..", "..", "examples", "zeespec", what)),
		why:                readFile(t, filepath.Join("..", "..", "examples", "zeespec", why)),
		export:             readFile(t, filepath.Join("..", "..", "examples", "zeespec", export)),
		"veritrellis.toml": "[paths]\nspecifications = [\".spec/*.md\", \"AGENTS.md\"]\n",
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
	if !strings.Contains(scan, "ZeeSpec "+what+"#what ") || !strings.Contains(scan, "ZeeSpec "+export+"#who ") ||
		strings.Contains(scan, export+"#what ") || strings.Contains(scan, why+"#why ") {
		t.Fatalf("unexpected ZeeSpec scan:\n%s", scan)
	}
	vt("init")
	vt("requirements", "import", "--apply")
	source := vt("requirement", what+"#what")
	if !strings.Contains(source, "Source: "+what+":3") || !strings.Contains(source, "Readers can restore their saved view") ||
		!strings.Contains(source, "Criterion: AC-001 The last saved view opens on the next launch. ("+what+":7)") ||
		strings.Contains(source, "This example") {
		t.Fatalf("unexpected source dimension:\n%s", source)
	}
	combined := vt("requirement", export+"#who")
	if !strings.Contains(combined, "Members manage their own saved views.") || strings.Contains(combined, "These generated instructions") ||
		strings.Contains(combined, "This example") || strings.Contains(combined, "Criterion:") {
		t.Fatalf("unexpected export dimension:\n%s", combined)
	}
	if status := vt("status"); !strings.Contains(status, "NEEDS_REVIEW "+export+"#who") {
		t.Fatalf("expected the dimension without criteria to remain pending:\n%s", status)
	}
	if output := vt("requirements", "import", "--apply"); strings.Count("\n"+output, "\nunchanged ") != 2 {
		t.Fatalf("expected unchanged reimport:\n%s", output)
	}
}
