package main

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"veritrellis/internal/project"
)

// TestBatchRunGroups checks that the plans sharing a run are prepared again
// together before the command starts and recorded in the same transaction.
func TestBatchRunGroups(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	markers := t.TempDir()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	write := func(name, content string) {
		t.Helper()
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, output)
		}
	}
	ok := func(args ...string) string {
		t.Helper()
		var output bytes.Buffer
		if err := run(ctx, args, func() (string, error) { return root, nil }, &output); err != nil {
			t.Fatalf("vt %v: %v\n%s", args, err, output.String())
		}
		return output.String()
	}
	runs := func(name string) int {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(markers, name))
		if os.IsNotExist(err) {
			return 0
		}
		if err != nil {
			t.Fatal(err)
		}
		return strings.Count(string(data), "run\n")
	}
	var spec, mapping strings.Builder
	spec.WriteString("## Requirements\n\n### Requirement: REQ-001 Example\n\n")
	mapping.WriteString("requirements:\n  - id: REQ-001\n    criteria:\n")
	for i := 1; i <= 5; i++ {
		selector := "smoke"
		if i == 5 {
			selector = "other"
		}
		fmt.Fprintf(&spec, "#### Scenario: SC-%03d Case %d\n\n", i, i)
		fmt.Fprintf(&mapping, "      - id: SC-%03d\n        tests: [%s]\n", i, selector)
	}
	write("openspec/specs/example/spec.md", spec.String())
	write("mapping.yaml", mapping.String())
	write("veritrellis.toml", fmt.Sprintf(`
[paths]
mappings = ["mapping.yaml"]

[security]
execution_mode = "local"
allow_network = true

[profiles.smoke]
selector = "smoke"
command = [%[1]q, "-test.run=^TestVerificationSubprocess$", "--", "count", %[2]q]
timeout_seconds = 10

[profiles.other]
selector = "other"
command = [%[1]q, "-test.run=^TestVerificationSubprocess$", "--", "count", %[3]q]
timeout_seconds = 10
`, filepath.ToSlash(executable), filepath.ToSlash(filepath.Join(markers, "smoke")), filepath.ToSlash(filepath.Join(markers, "other"))))
	git("init", "--quiet")
	git("config", "--local", "core.autocrlf", "false")
	git("add", "openspec", "mapping.yaml", "veritrellis.toml")
	git("-c", "user.name=VeriTrellis", "-c", "user.email=vt@example.test", "-c", "commit.gpgsign=false", "commit", "-qm", "Fixture")
	ok("init")
	ok("requirements", "import", "--apply")

	batch, err := project.PrepareAllVerification(ctx, root)
	if err != nil || len(batch.Plans) != 5 {
		t.Fatalf("expected five planned checks: %v %+v", err, batch)
	}
	db, err := sql.Open("sqlite", filepath.Join(root, ".veritrellis", "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	evidence := func() int {
		t.Helper()
		var count int
		if err := db.QueryRow("SELECT count(*) FROM verification_evidence").Scan(&count); err != nil {
			t.Fatal(err)
		}
		return count
	}
	setBody := func(body string) {
		t.Helper()
		if _, err := db.Exec("UPDATE criterion SET body = ? WHERE external_id = 'SC-003'", body); err != nil {
			t.Fatal(err)
		}
	}

	// A valid individual approval is not membership in this batch.
	selected := project.NewSharedRuns(batch.Plans[:1])
	outside := batch.Plans[4]
	if _, err := selected.Execute(ctx, outside, outside.Approval); err == nil || runs("other") != 0 || selected.Runs() != 0 || evidence() != 0 {
		t.Fatalf("outside plan: launches=%d reported=%d evidence=%d error=%v", runs("other"), selected.Runs(), evidence(), err)
	}

	// A later plan of the shared run changed after approval: nothing runs or is recorded.
	var original string
	if err := db.QueryRow("SELECT body FROM criterion WHERE external_id = 'SC-003'").Scan(&original); err != nil {
		t.Fatal(err)
	}
	setBody(original + " changed")
	shared := project.NewSharedRuns(batch.Plans)
	_, err = shared.Execute(ctx, batch.Plans[0], batch.Plans[0].Approval)
	if err == nil || !strings.Contains(err.Error(), "REQ-001 / SC-003 [smoke] shares this run") {
		t.Fatalf("expected the changed criterion to block its shared run, got %v", err)
	}
	if runs("smoke") != 0 || evidence() != 0 || shared.Runs() != 0 {
		t.Fatalf("a blocked shared run must start no command and record nothing: runs=%d evidence=%d", runs("smoke"), evidence())
	}

	// Restored, the group runs once and records every plan together.
	setBody(original)
	shared = project.NewSharedRuns(batch.Plans)
	first, err := shared.Execute(ctx, batch.Plans[0], batch.Plans[0].Approval)
	if err != nil {
		t.Fatal(err)
	}
	if runs("smoke") != 1 || evidence() != 4 {
		t.Fatalf("the first plan should run the shared command once and record its four plans: runs=%d evidence=%d", runs("smoke"), evidence())
	}
	ids := map[int64]bool{first.ID: true}
	for _, plan := range batch.Plans[1:] {
		result, err := shared.Execute(ctx, plan, plan.Approval)
		if err != nil {
			t.Fatal(err)
		}
		if result.Outcome != "PASSED" || ids[result.ID] {
			t.Fatalf("each plan needs its own passing record: %+v", result)
		}
		ids[result.ID] = true
		var hash string
		if err := db.QueryRow("SELECT plan_hash FROM verification_evidence WHERE id = ?", result.ID).Scan(&hash); err != nil || hash != plan.Approval {
			t.Fatalf("evidence %d does not belong to %s: %v %q", result.ID, plan.Criterion, err, hash)
		}
	}
	if shared.Runs() != 2 || runs("smoke") != 1 || runs("other") != 1 || evidence() != 5 {
		t.Fatalf("expected one run per distinct command: runs=%d smoke=%d other=%d evidence=%d", shared.Runs(), runs("smoke"), runs("other"), evidence())
	}

	// A single approved check records the same context as its shared record.
	single, err := project.ExecuteVerification(ctx, batch.Plans[1], batch.Plans[1].Approval)
	if err != nil {
		t.Fatal(err)
	}
	var grouped, alone string
	query := "SELECT plan_hash || environment_hash || command_json || evidence_type || evidence_origin || context_portable || context_strict FROM verification_evidence WHERE id = ?"
	sharedID := int64(0)
	if err := db.QueryRow("SELECT min(id) FROM verification_evidence WHERE plan_hash = ?", batch.Plans[1].Approval).Scan(&sharedID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(query, sharedID).Scan(&grouped); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(query, single.ID).Scan(&alone); err != nil {
		t.Fatal(err)
	}
	if grouped != alone {
		t.Fatalf("shared and single records differ:\n%s\n%s", grouped, alone)
	}
}
