package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestImportBMAD(t *testing.T) {
	root := t.TempDir()
	const prd = "_bmad-output/initiative-views/prd-views/prd.md"
	const story = "_bmad-output/initiative-views/tickets/story-restore.md"
	const epics = "_bmad-output/planning-artifacts/epics.md"
	for name, content := range map[string]string{
		prd:                readFile(t, filepath.Join("..", "..", "examples", "bmad", prd)),
		story:              readFile(t, filepath.Join("..", "..", "examples", "bmad", story)),
		epics:              readFile(t, filepath.Join("..", "..", "examples", "bmad", epics)),
		"veritrellis.toml": "[paths]\nspecifications = [\"_bmad-output/**/*.md\"]\n",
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
	for _, id := range []string{prd + "#FR1", prd + "#NFR1", story + "#story", epics + "#story-1.1", epics + "#story-1.2"} {
		if !strings.Contains(scan, "BMAD "+id+" ") {
			t.Fatalf("BMAD requirement missing from scan:\n%s", scan)
		}
	}
	if strings.Contains(scan, epics+"#FR1 ") {
		t.Fatalf("requirements inventory was imported as declarations:\n%s", scan)
	}
	vt("init")
	vt("requirements", "import", "--apply")
	for id, expected := range map[string][]string{
		prd + "#FR1":         {"Source: " + prd + ":5", "Keep each saved view"},
		prd + "#NFR1":        {"Source: " + prd + ":9"},
		story + "#story":     {"Source: " + story + ":1", "Criterion: R1 When the reader returns", story + ":9"},
		epics + "#story-1.1": {"Criterion: scenario-1 **Given** a saved view", epics + ":13", "**Then** the saved view is shown"},
		epics + "#story-1.2": {"Criterion: AC-001 With no saved view"},
	} {
		details := vt("requirement", id)
		for _, snippet := range expected {
			if !strings.Contains(details, snippet) {
				t.Fatalf("missing content for %s (%s):\n%s", id, snippet, details)
			}
		}
	}
	if output := vt("requirements", "import", "--apply"); strings.Count("\n"+output, "\nunchanged ") != 5 {
		t.Fatalf("expected unchanged reimport:\n%s", output)
	}
}
