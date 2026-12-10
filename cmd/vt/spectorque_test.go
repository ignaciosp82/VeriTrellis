package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestImportSpecTorque(t *testing.T) {
	root := t.TempDir()
	const source = "specs/saved-views/spec.md"
	const export = "exports/views.spectorque.json"
	content := readFile(t, filepath.Join("..", "..", "examples", "spectorque", source))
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
	write("veritrellis.toml", "[paths]\nspecifications = [\"exports/*.spectorque.json\", \"specs/*/spec.md\"]\n")
	manifest, err := json.Marshal(map[string]any{
		"written": false,
		"artifacts": []map[string]any{
			{"path": source, "role": "spec", "framework": "generic", "featureId": "specs/saved-views", "archived": false, "content": content},
			{"path": "specs/saved-views/plan.md", "role": "plan", "content": content},
			{"path": "specs/archived/spec.md", "role": "spec", "archived": true, "content": content},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	write(export, string(manifest))
	vt := func(args ...string) (string, error) {
		t.Helper()
		var output bytes.Buffer
		err := run(context.Background(), args, func() (string, error) { return root, nil }, &output)
		return output.String(), err
	}
	ok := func(args ...string) string {
		t.Helper()
		out, err := vt(args...)
		if err != nil {
			t.Fatalf("vt %v: %v\n%s", args, err, out)
		}
		return out
	}
	scan := ok("scan")
	if !strings.Contains(scan, "SpecTorque "+source+"#FR-001 ") || strings.Contains(scan, "plan.md") || strings.Contains(scan, "archived") {
		t.Fatalf("unexpected SpecTorque scan output:\n%s", scan)
	}
	ok("init")
	ok("requirements", "import", "--apply")
	if result := ok("requirement", source+"#FR-001"); !strings.Contains(result, "Source: "+source+":7") {
		t.Fatalf("missing original artifact line:\n%s", result)
	}
	if result := ok("requirement", source+"#acceptance"); !strings.Contains(result, "Criterion: SC-001 Given a stored view") ||
		!strings.Contains(result, source+":11") {
		t.Fatalf("missing acceptance criterion from the embedded artifact:\n%s", result)
	}
	write(source, content)
	if output := ok("requirements", "import", "--apply"); strings.Count("\n"+output, "\nunchanged ") != 2 {
		t.Fatalf("expected equivalent direct and embedded sources to import once:\n%s", output)
	}
	write(source, strings.Replace(content, "restore the last saved view", "open a different view", 1))
	write(export, `{"artifacts":[{"path":"specs/saved-views/spec.md","role":"spec","hash":"abc"}]}`)
	if _, err := vt("requirements", "import", "--apply"); err == nil ||
		!strings.Contains(err.Error(), "has no embedded specification content") {
		t.Fatalf("expected analysis-only export to be rejected, got %v", err)
	}
	if result := ok("requirement", source+"#FR-001"); strings.Contains(result, "open a different view") {
		t.Fatalf("rejected export allowed a partial import:\n%s", result)
	}
}
