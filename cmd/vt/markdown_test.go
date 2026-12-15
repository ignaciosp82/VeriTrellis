package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestImportGenericMarkdown(t *testing.T) {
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
	write("veritrellis.toml", "[paths]\nspecifications = [\"docs/**/*.md\", \"docs/nested/spec.md\", \"openspec/**/*.md\"]\n")
	write("openspec/specs/current/spec.md", "## Requirements\n\n### Requirement: OS-001 Current capability\n")
	write("openspec/changes/draft/spec.md", "## REQ-998 Draft must not be imported\n")
	write("unconfigured.md", "## REQ-997 Unconfigured Markdown\n")
	const source = "docs/nested/spec.md"
	content := "# Guide\n\n<!-- veritrellis:ignore -->\n## REQ-999: Ignored example\n<!-- veritrellis:resume -->\n\n" +
		"````markdown\n```\n## REQ-996 Fenced example\n```\n````\n\n" +
		"## REQ-001: Save preferences\n\nStore the user's preference.\n\n### Acceptance criteria\n" +
		"- AC-001: Preserve the choice\n\n#### SC-002. Display the saved choice\n"
	write(source, content)
	scan := ok("scan")
	if strings.Count(scan, "Markdown REQ-001") != 1 || strings.Count(scan, "OpenSpec OS-001") != 1 ||
		strings.Contains(scan, "REQ-99") || !strings.Contains(scan, "Scenario: AC-001 Preserve the choice ("+source+":18)") {
		t.Fatalf("unexpected scan:\n%s", scan)
	}
	ok("init")
	if preview := ok("requirements", "import"); !strings.Contains(preview, "add REQ-001") {
		t.Fatalf("missing import preview:\n%s", preview)
	}
	if _, err := runVT("requirement", "REQ-001"); err == nil {
		t.Fatal("preview should not create a requirement")
	}
	ok("requirements", "import", "--apply")
	if details := ok("requirement", "REQ-001"); !strings.Contains(details, "Store the user's preference.") ||
		!strings.Contains(details, "Source: "+source+":13") ||
		!strings.Contains(details, "Criterion: AC-001 Preserve the choice ("+source+":18)") ||
		!strings.Contains(details, "Criterion: SC-002 Display the saved choice ("+source+":20)") {
		t.Fatalf("missing persisted criterion or source:\n%s", details)
	}
	if out := ok("requirements", "import", "--apply"); !strings.Contains(out, "unchanged REQ-001") {
		t.Fatalf("expected unchanged reimport:\n%s", out)
	}
	if got := readFile(t, filepath.Join(root, source)); got != content {
		t.Fatal("import changed the source file")
	}
	write("openspec/specs/conflict/spec.md", "## Requirements\n\n### Requirement: REQ-001 Conflicting capability\n")
	if out, _ := runVT("requirements", "import"); !strings.Contains(out, "conflict REQ-001") ||
		!strings.Contains(ok("requirement", "REQ-001"), "REQ-001 Save preferences") {
		t.Fatalf("preview failed to disclose conflict or changed stored data: %s", out)
	}
	if out, err := runVT("requirements", "import", "--apply"); err == nil || !strings.Contains(out, "conflict REQ-001") {
		t.Fatalf("expected a cross-format ID collision, got %v:\n%s", err, out)
	}
	if details := ok("requirement", "REQ-001"); !strings.Contains(details, "REQ-001 Save preferences") {
		t.Fatalf("conflicting import changed the existing requirement:\n%s", details)
	}
	write("docs/provider.md", "# Unknown provider\n\n## REQ-777: Read fallback text\n")
	write("veritrellis.toml", "[paths]\nimporter = \"markdown\"\nspecifications = [\"docs/provider.md\"]\n")
	if preview := ok("requirements", "import"); !strings.Contains(preview, "add REQ-777 Read fallback text") {
		t.Fatalf("explicit Markdown fallback omitted the requirement: %s", preview)
	}
	write("veritrellis.toml", "[paths]\nspecifications = [\"../outside.md\"]\n")
	if _, err := runVT("scan"); err == nil || !strings.Contains(err.Error(), "relative to the project") {
		t.Fatalf("expected an out-of-project pattern to be rejected, got %v", err)
	}
}
