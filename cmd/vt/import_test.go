package main

import (
	"bytes"
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestImportOpenSpecProject(t *testing.T) {
	root := t.TempDir()
	source := "openspec/specs/requirements-import/spec.md"
	content := readFile(t, filepath.Join("..", "..", source))
	writeSpec := func(path, body string) {
		t.Helper()
		file := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	writeSpec(source, content)
	writeSpec("openspec/specs/boundaries/spec.md", "\uFEFF##  Requirements\n"+
		"### Requirement: DEMO-001 Visible\nThe system SHALL keep this text.\n"+
		"<!--\n#### Scenario: DEMO-001-99 Hidden\n-->\n"+
		"#### Scenario: DEMO-001-01 Visible case\n- **THEN** keep this condition\n"+
		"### Notes\n#### Scenario: DEMO-001-98 Unrelated\n")
	writeSpec("openspec/changes/proposal/spec.md", "## Requirements\n\n### Requirement: IMP-999 Pending change\n")
	writeSpec("veritrellis.toml", "[paths]\nmappings = [\"specs/test-mappings.yaml\"]\n")
	mappings := readFile(t, filepath.Join("..", "..", "verification", "test-mappings.yaml"))
	writeSpec("specs/test-mappings.yaml", mappings)
	command := func(args ...string) (string, error) {
		t.Helper()
		var out bytes.Buffer
		err := run(context.Background(), args, func() (string, error) { return root, nil }, &out)
		return out.String(), err
	}
	ok := func(args ...string) string {
		t.Helper()
		out, err := command(args...)
		if err != nil {
			t.Fatalf("vt %v: %v\n%s", args, err, out)
		}
		return out
	}
	if scan := ok("scan"); !strings.Contains(scan, "OpenSpec IMP-002") || !strings.Contains(scan, "Scenario: IMP-002-01") || strings.Contains(scan, "IMP-999") {
		t.Fatalf("unexpected scan output:\n%s", scan)
	}
	ok("init")
	db, err := sql.Open("sqlite", filepath.Join(root, ".veritrellis", "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	count := func(query string) int {
		t.Helper()
		var n int
		if err := db.QueryRow(query).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	preview := ok("requirements", "import")
	if !strings.Contains(preview, "add IMP-002") || count("SELECT count(*) FROM requirement") != 0 {
		t.Fatalf("preview should report import and leave storage empty:\n%s", preview)
	}
	if applied := ok("requirements", "import", "--apply"); !strings.Contains(applied, "add IMP-002") || !strings.Contains(applied, "Scenario: IMP-002-01") {
		t.Fatalf("apply omitted the reviewed import plan: %s", applied)
	}
	details := ok("requirement", "DEMO-001")
	if !strings.Contains(details, "DEMO-001-01 Visible case") || !strings.Contains(details, "keep this condition") ||
		strings.Contains(details, "Hidden") || strings.Contains(details, "Unrelated") {
		t.Fatal(details)
	}
	if details := ok("requirement", "IMP-002"); !strings.Contains(details, "Criterion: IMP-002-01 Import an OpenSpec scenario") ||
		!strings.Contains(details, "Mapped test: veritrellis/cmd/vt::TestImportOpenSpecProject (specs/test-mappings.yaml)") ||
		strings.Contains(details, "Historical evidence") {
		t.Fatalf("expected a criterion mapping without evidence:\n%s", details)
	}
	if got := readFile(t, filepath.Join(root, source)); got != content {
		t.Fatal("import changed the source file")
	}
	var rowID, line int
	var origin, title string
	if err := db.QueryRow(`
		SELECT criterion.id, requirement.source, criterion.line, criterion.title
		FROM criterion JOIN requirement ON requirement.id = criterion.requirement_id
		WHERE requirement.external_id = 'IMP-002' AND criterion.external_id = 'IMP-002-01'`).
		Scan(&rowID, &origin, &line, &title); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(content, "\n")
	if origin != source || line < 1 || line > len(lines) || !strings.HasPrefix(lines[line-1], "#### Scenario: IMP-002-01 ") {
		t.Fatalf("wrong source location: %s:%d", origin, line)
	}
	writeSpec(source, strings.Replace(content, "IMP-002-01 "+title, "IMP-002-01 Renamed scenario", 1))
	if out := ok("requirements", "import", "--apply"); !strings.Contains(out, "update IMP-002") {
		t.Fatalf("expected update:\n%s", out)
	}
	if err := db.QueryRow("SELECT title FROM criterion WHERE id = ?", rowID).Scan(&title); err != nil || title != "Renamed scenario" {
		t.Fatalf("expected update of the same criterion: %q, %v", title, err)
	}
	if details := ok("requirement", "IMP-002"); !strings.Contains(details, "Criterion: IMP-002-01 Renamed scenario") ||
		!strings.Contains(details, "Mapped test: veritrellis/cmd/vt::TestImportOpenSpecProject") {
		t.Fatalf("mapping should survive a scenario rename:\n%s", details)
	}
	writeSpec("specs/test-mappings.yaml", strings.Replace(mappings, "IMP-002-01", "IMP-002-99", 1))
	if _, err := command("requirement", "IMP-002"); err == nil ||
		!strings.Contains(err.Error(), `mapping "specs/test-mappings.yaml": unknown criterion "IMP-002-99"`) {
		t.Fatalf("expected a diagnostic for an unknown criterion, got %v", err)
	}
	beforeCount := count("SELECT count(*) FROM criterion")
	if out := ok("requirements", "import", "--apply"); !strings.Contains(out, "unchanged IMP-002") {
		t.Fatalf("expected unchanged reimport:\n%s", out)
	}
	if count("SELECT count(*) FROM criterion") != beforeCount || count("SELECT id FROM criterion WHERE external_id='IMP-002-01'") != rowID || count("SELECT count(*) FROM requirement WHERE external_id='IMP-002'") != 1 {
		t.Fatal("unchanged import replaced the criterion or created duplicates")
	}
	before := count("SELECT count(*) FROM requirement")
	writeSpec("openspec/specs/conflict/spec.md", "## Requirements\n\n### Requirement: IMP-002 Conflicting source\n")
	out, err := command("requirements", "import", "--apply")
	if err == nil || !strings.Contains(out, "conflict IMP-002") || count("SELECT count(*) FROM requirement") != before {
		t.Fatalf("expected conflict without writes, got %v:\n%s", err, out)
	}

	// The ID left its file, so the same requirement continues in the other one.
	if _, err := db.Exec(`INSERT INTO verification_evidence (criterion_id, revision, selector, profile, plan_hash, environment_hash, command_json, result, duration_ms, evidence_uid)
		VALUES (?, 'old', 'test', 'smoke', 'plan', 'env', '[]', 'PASSED', 1, 'move')`, rowID); err != nil {
		t.Fatal(err)
	}
	writeSpec("specs/test-mappings.yaml", "requirements: []\n")
	writeSpec(source, strings.Replace(content, "Requirement: IMP-002 ", "Requirement: IMP-902 ", 1))
	writeSpec("openspec/specs/conflict/spec.md", "## Requirements\n\n### Requirement: IMP-002 Moved\n\n#### Scenario: IMP-002-01 Kept\n")
	if out := ok("requirements", "import", "--apply"); !strings.Contains(out, "move IMP-002 Moved (openspec/specs/conflict/spec.md:3)") ||
		!strings.Contains(out, "Moved from "+source) || !strings.Contains(out, "retire-criteria IMP-002 ") {
		t.Fatalf("expected a move that retires one criterion:\n%s", out)
	}
	if count("SELECT id FROM criterion WHERE external_id='IMP-002-01' AND retired=0 AND requirement_id=(SELECT id FROM requirement WHERE external_id='IMP-002')") != rowID ||
		count("SELECT retired FROM criterion WHERE external_id='IMP-002-02' AND requirement_id=(SELECT id FROM requirement WHERE external_id='IMP-002')") != 1 {
		t.Fatal("the move did not keep the criterion or retire the missing one")
	}
	if out := ok("history", "IMP-002"); !strings.Contains(out, "PASSED") {
		t.Fatalf("the move lost the evidence:\n%s", out)
	}
	if out := ok("requirements", "import"); !strings.Contains(out, "unchanged IMP-002") {
		t.Fatalf("expected no changes after the move:\n%s", out)
	}
}
