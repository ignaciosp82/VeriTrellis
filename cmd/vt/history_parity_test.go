package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"veritrellis/internal/project"
)

// TestHistoryQueryParity compares the same evidence in three layouts. Produce
// real linked attempts first, then remove only the additive history structures
// to recover schema 12, and finally upgrade that legacy database with vt init.
func TestHistoryQueryParity(t *testing.T) {
	p := everydayProject{t, t.TempDir()}
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	queue := filepath.Join(t.TempDir(), "outcomes")
	if err := os.WriteFile(queue, []byte("pass\npass\nfail\n"), 0600); err != nil {
		t.Fatal(err)
	}
	p.write("openspec/specs/auth/spec.md", gateSpec+"\n#### Scenario: SC-002 Review\n")
	p.write("mapping.yaml", "requirements:\n  - id: REQ-001\n    criteria:\n      - id: SC-001\n        tests: [login]\n      - id: SC-002\n        manual: true\n")
	p.write(".gitignore", ".veritrellis/\n")
	p.write("allow.toml", "[quality_gates]\nminimum_verified_percentage = 0\nmaximum_regressions = 1\n")
	p.write("gate.toml", "[quality_gates]\nminimum_verified_percentage = 100\nmaximum_regressions = 0\n")
	p.write("veritrellis.toml", fmt.Sprintf(`[paths]
mappings = ["mapping.yaml"]
[security]
execution_mode = "local"
allow_network = true
[quality]
minimum_attempts = 2
[profiles.login]
selector = "login"
command = [%q, "-test.run=^TestVerificationSubprocess$", "--", "sequence", %q]
timeout_seconds = 30
`, filepath.ToSlash(executable), filepath.ToSlash(queue)))
	p.git("init", "--quiet")
	p.commit()
	p.ok("init")
	p.ok("requirements", "import", "--apply")
	review := func() {
		p.ok("evidence", "add-manual", "--requirement", "REQ-001", "--criterion", "SC-002", "--author", "Reviewer", "--result", "passed", "--description", "Checked login")
	}
	p.verifyAll()
	review()
	p.write("notes.txt", "Candidate")
	p.commit()
	review()
	p.verifyAll()
	_, approval, _ := strings.Cut(p.ok("verify", "--all", "--dry-run"), "Approval: ")
	if out, err := p.vt("verify", "--all", "--approve", strings.TrimSpace(approval)); err == nil || !strings.Contains(out, "FAILED") {
		t.Fatalf("missing failed retry: %s %v", out, err)
	}

	db, err := sql.Open("sqlite", filepath.ToSlash(filepath.Join(p.root, ".veritrellis", "state.db")))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	scalar := func(query string, want int) {
		t.Helper()
		var got int
		if err := db.QueryRow(query).Scan(&got); err != nil || got != want {
			t.Fatalf("%s: got %d want %d: %v", query, got, want, err)
		}
	}
	snapshot := func(version int) map[string]string {
		t.Helper()
		scalar("PRAGMA user_version", version)
		out := map[string]string{
			"history": p.ok("history", "--format", "json", "REQ-001"),
			"trend":   p.ok("history", "--trend", "--format", "json"),
			"quality": p.ok("history", "--flaky", "--all", "--format", "json"),
			"status":  p.ok("status", "--format", "json"),
		}
		var entries project.RequirementHistory
		var trend project.VerificationTrend
		var quality project.TestQuality
		if err := json.Unmarshal([]byte(out["history"]), &entries); err != nil || len(entries.Entries) != 5 {
			t.Fatalf("history: %v %+v", err, entries)
		}
		if err := json.Unmarshal([]byte(out["trend"]), &trend); err != nil || len(trend.Revisions) != 2 || len(trend.Revisions[1].Regressions) != 1 {
			t.Fatalf("trend: %v %+v", err, trend)
		}
		if err := json.Unmarshal([]byte(out["quality"]), &quality); err != nil || quality.Counts[project.QualityFlaky] != 1 || quality.Counts[project.QualityConsistent] != 1 {
			t.Fatalf("quality: %v %+v", err, quality)
		}
		gate := func(file, want string, wantErr error, extra ...string) {
			t.Helper()
			for _, format := range []string{"text", "json"} {
				args := []string{"gate", "--policy", filepath.Join(p.root, file), "--format", format}
				result, err := p.vt(append(args, extra...)...)
				if !errors.Is(err, wantErr) {
					t.Fatalf("expected %s: %s %v", want, result, err)
				}
				if format == "json" {
					var decision project.GateDecision
					if err := json.Unmarshal([]byte(result), &decision); err != nil || decision.EvaluatedAt.IsZero() || len(decision.Rules) != 2 || decision.Result != want {
						t.Fatalf("gate JSON: %s %v", result, err)
					}
					// CLI evaluations occur at different instants. Preserve every
					// other byte, including rule order and observed values.
					stamp, err := decision.EvaluatedAt.MarshalJSON()
					if err != nil {
						t.Fatal(err)
					}
					result = strings.Replace(result, `"evaluated_at":`+string(stamp), `"evaluated_at":null`, 1)
				}
				out["gate "+want+" "+format] = result
			}
		}
		gate("gate.toml", "FAILED", errGateFailed, "--base", "HEAD^")
		gate("allow.toml", "PASSED", nil, "--base", "HEAD^")
		gate("allow.toml", "INDETERMINATE", errGateIncomplete)
		scalar("PRAGMA user_version", version)
		return out
	}
	scalar("SELECT count(*) FROM history_evidence_link", 3)
	linked := snapshot(16)
	if _, err := db.Exec(restoreLegacyHistorySQL); err != nil {
		t.Fatal(err)
	}
	legacy := snapshot(12)
	p.ok("init")
	scalar("SELECT count(*) FROM history_automated WHERE history_run IS NULL", 3)
	upgraded := snapshot(16)
	for cmd, want := range legacy {
		for layout, got := range map[string]string{"linked": linked[cmd], "upgraded": upgraded[cmd]} {
			if got != want {
				t.Errorf("%s %s differs from legacy\ngot %s\nwant %s", layout, cmd, got, want)
			}
		}
	}
}

func TestHistoryLinkRollback(t *testing.T) {
	p := newRequestProject(t, "")
	db := diagnosticsDB(t, p)
	if _, err := db.Exec("CREATE TRIGGER skip_link BEFORE INSERT ON history_evidence_link BEGIN SELECT RAISE(IGNORE); END"); err != nil {
		t.Fatal(err)
	}
	out, err := p.vt("verify", "--all", "--approve", approveAll(t, p))
	if err == nil || !strings.Contains(err.Error()+out, "incomplete history write") {
		t.Errorf("missing link did not abort publication: %s %v", out, err)
	}
	for _, table := range []string{"verification_evidence", "history_run", "history_fact", "history_definition", "history_evidence_link"} {
		var n int
		if err := db.QueryRow("SELECT count(*) FROM " + table).Scan(&n); err != nil || n != 0 {
			t.Errorf("%s after rollback: count=%d err=%v", table, n, err)
		}
	}
}

// Only for disposable schema 16 test databases.
const restoreLegacyHistorySQL = `DROP VIEW history_manual;
DROP VIEW history_automated;
DROP TABLE history_compact_link;
DROP TABLE history_compact_group;
DROP TABLE history_evidence_link;
DROP TABLE history_assignment;
DROP TABLE history_fact;
DROP TABLE history_run_definition;
DROP TABLE history_definition;
DROP TABLE history_run;
DROP TABLE history_local_project;
PRAGMA user_version=12;`
