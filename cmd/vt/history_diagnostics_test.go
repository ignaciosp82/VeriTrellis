package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"veritrellis/internal/project"
)

func diagnosticsDB(t *testing.T, p requestProject) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.ToSlash(filepath.Join(p.root, ".veritrellis", "state.db")))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

// Compare both encodings and keep null distinct from a missing field or zero.
func checkHistoryDiagnostics(t *testing.T, p requestProject, runs, partial int64) project.HistoryDiagnostics {
	t.Helper()
	var stats project.HistoryDiagnostics
	for _, verb := range []string{"status", "stats"} {
		out := p.ok("history", verb, "--format", "json")
		var d project.HistoryDiagnostics
		if err := json.Unmarshal([]byte(out), &d); err != nil {
			t.Fatal(err)
		}
		if d.Provider != "sqlite" || d.SchemaVersion < 13 || d.Runs != runs || d.PartialRuns != partial || d.SyncSupported || !strings.Contains(out, `"pending_records": null`) || !strings.Contains(out, `"sync_supported": false`) || (d.HistoryStorage != nil) != (verb == "stats") {
			t.Fatalf("unexpected %s output: %s", verb, out)
		}
		text := p.ok("history", verb)
		for _, line := range []string{fmt.Sprintf("Runs: %d", runs), fmt.Sprintf("Partial runs: %d", partial), "Pending records: unknown", "Synchronization: unsupported"} {
			if !strings.Contains(text, line+"\n") {
				t.Fatalf("missing %q in %s", line, text)
			}
		}
		if verb == "stats" {
			stats = d
			for label, n := range map[string]int64{"Definitions": d.Definitions, "Definition references": d.DefinitionReferences, "Facts": d.Facts, "Logical bytes": d.LogicalBytes, "Stored bytes": d.StoredBytes, "Deduplication saved bytes": d.DeduplicationSavedBytes, "Compression saved bytes": d.CompressionSavedBytes, "Database bytes (all projects)": d.DatabaseBytes} {
				if !strings.Contains(text, fmt.Sprintf("%s: %d\n", label, n)) {
					t.Fatalf("incorrect %s in %s", label, text)
				}
			}
		}
	}
	return stats
}

func TestHistoryDiagnosticsEmpty(t *testing.T) {
	p := newRequestProject(t, "")
	d := checkHistoryDiagnostics(t, p, 0, 0)
	if d.DatabaseBytes <= 0 || *d.HistoryStorage != (project.HistoryStorage{DatabaseBytes: d.DatabaseBytes}) {
		t.Fatalf("empty stats: %+v", d.HistoryStorage)
	}
	for _, args := range [][]string{{"stats", "extra"}, {"status", "--format", "xml"}, {"stats", "--trend"}} {
		if _, err := p.vt(append([]string{"history"}, args...)...); err == nil {
			t.Fatalf("accepted %v", args)
		}
	}
	db := diagnosticsDB(t, p)
	if _, err := db.Exec("UPDATE requirement SET external_id='stats' WHERE external_id='ORD-001'"); err != nil {
		t.Fatal(err)
	}
	if out := p.ok("history", "--", "stats"); !strings.Contains(out, "Verification history for stats") {
		t.Fatal(out)
	}
}

func TestHistoryDiagnosticsRepeated(t *testing.T) {
	p := newRequestProject(t, "")
	// Use a compressible selector. Random project-scoped hashes can legitimately
	// make even a large scope cheaper to store uncompressed.
	selector := strings.Repeat("accept", 128)
	config := readFile(t, filepath.Join(p.root, "veritrellis.toml"))
	mapping := readFile(t, filepath.Join(p.root, "mapping.yaml"))
	p.write("veritrellis.toml", strings.Replace(config, `selector = "accept"`, fmt.Sprintf("selector = %q", selector), 1))
	p.write("mapping.yaml", strings.Replace(mapping, "[accept]", "["+selector+"]", 1))
	p.commit("Compressible selector")
	p.ok("requirements", "import", "--apply")
	approval := approveAll(t, p)
	for range 2 {
		if out, err := p.vt("verify", "--all", "--approve", approval); err == nil || !strings.Contains(out, "Ran 2 distinct check commands") {
			t.Fatalf("expected mixed run: %s %v", out, err)
		}
	}
	d := checkHistoryDiagnostics(t, p, 2, 0)
	db := diagnosticsDB(t, p)
	var stored, logical, unique int64
	if err := db.QueryRow(`SELECT
 (SELECT sum(length(metadata)) FROM history_run)+(SELECT sum(length(payload)) FROM history_fact)+(SELECT sum(length(payload)) FROM history_definition),
 (SELECT sum(bytes) FROM history_run)-(SELECT sum(length(id)) FROM history_fact)-(SELECT sum(length(id)) FROM history_run_definition),
 (SELECT sum(length(payload)) FROM history_definition)`).Scan(&stored, &logical, &unique); err != nil {
		t.Fatal(err)
	}
	if d.Facts != 14 || d.Definitions == 0 || d.DefinitionReferences != 2*d.Definitions || d.LogicalBytes != logical || d.StoredBytes != stored || d.DeduplicationSavedBytes != unique || d.CompressionSavedBytes <= 0 || d.CompressionSavedBytes != logical-stored-unique {
		t.Fatalf("stats %+v, stored=%d logical=%d unique=%d", d.HistoryStorage, stored, logical, unique)
	}
	// Reuse savings can hide a small orphan if only aggregate counts are compared.
	if _, err := db.Exec(`INSERT INTO history_definition SELECT project,'profile','orphan',x'7b7d' FROM history_run LIMIT 1`); err != nil {
		t.Fatal(err)
	}
	if out, err := p.vt("history", "stats"); err == nil || out != "" {
		t.Fatalf("orphan accepted: %q, %v", out, err)
	}
}

func TestHistoryDiagnosticsPartial(t *testing.T) {
	p := newRequestProject(t, "")
	db := diagnosticsDB(t, p)
	if _, err := db.Exec(`CREATE TRIGGER stop_second BEFORE INSERT ON history_fact
 WHEN NEW.kind='process' AND EXISTS (SELECT 1 FROM history_fact WHERE kind='process')
 BEGIN SELECT RAISE(ABORT,'second command fault'); END`); err != nil {
		t.Fatal(err)
	}
	if out, err := p.vt("verify", "--all", "--approve", approveAll(t, p)); err == nil || !strings.Contains(out+err.Error(), "second command fault") {
		t.Fatalf("expected partial invocation: %s %v", out, err)
	}
	d := checkHistoryDiagnostics(t, p, 1, 1)
	if d.Facts != 4 || d.DeduplicationSavedBytes != 0 {
		t.Fatalf("partial stats: %+v", d.HistoryStorage)
	}
}

func TestHistoryDiagnosticsInvalid(t *testing.T) {
	p := newRequestProject(t, "")
	if out, err := p.vt("verify", "--all", "--approve", approveAll(t, p)); err == nil || !strings.Contains(out, "Ran 2 distinct check commands") {
		t.Fatalf("expected mixed run: %s %v", out, err)
	}
	db := diagnosticsDB(t, p)
	for _, query := range []string{"UPDATE history_run SET bytes=bytes+1", "UPDATE history_run SET bytes=bytes-1; UPDATE history_fact SET payload=zeroblob(length(payload))", "PRAGMA user_version=12"} {
		if _, err := db.Exec(query); err != nil {
			t.Fatal(err)
		}
		for _, format := range []string{"text", "json"} {
			if out, err := p.vt("history", "stats", "--format", format); err == nil || out != "" {
				t.Fatalf("accepted %s: %q, %v", query, out, err)
			}
		}
	}
}

func TestHistoryBinaryRunAlias(t *testing.T) {
	p := newRequestProject(t, "")
	_, _ = p.vt("verify", "--all", "--approve", approveAll(t, p))
	checkHistoryDiagnostics(t, p, 1, 0)
	if !strings.Contains(p.ok("history", "doctor", "--security"), "run_headers: passed") {
		t.Fatal("missing header observation")
	}
	db := diagnosticsDB(t, p)
	if _, err := db.Exec("INSERT INTO history_run SELECT project, CAST(run AS BLOB), current_scope,metadata,checksum,manifest,records,bytes FROM history_run"); err != nil {
		t.Fatal(err)
	}
	if out, err := p.vt("history", "doctor", "--security"); err == nil || out != "" {
		t.Fatal("reported ambiguous security state")
	}
	for _, verb := range []string{"status", "stats"} {
		if out, err := p.vt("history", verb, "--format", "json"); err == nil || out != "" {
			t.Errorf("%s returned ambiguous totals", verb)
		}
	}
}

func TestHistorySecurityDoctor(t *testing.T) {
	p := newRequestProject(t, "")
	p.blocked("vt history doctor --security", "history")
	for _, args := range [][]string{{}, {"--security=false"}, {"--security", "extra"}, {"--security", "--format", "xml"}} {
		if _, err := p.vt(append([]string{"history", "doctor"}, args...)...); err == nil {
			t.Fatal("accepted invalid options", args)
		}
	}
	inspect := func() map[string]string {
		t.Helper()
		var report project.HistorySecurity
		out := p.ok("history", "doctor", "--security", "--format", "json")
		if err := json.Unmarshal([]byte(out), &report); err != nil || report.Provider != "sqlite" || strings.Contains(out, p.root) {
			t.Fatal("invalid security report")
		}
		controls := map[string]string{}
		for _, c := range report.Controls {
			controls[c.Name] = c.Status
		}
		return controls
	}
	c := inspect()
	if c["snapshot_read"] != "passed" || c["run_headers"] != "unknown" || c["committed_policy_match"] != "passed" || c["filesystem_permissions"] != "unknown" || c["provider_audit"] != "unsupported" || c["signed_history"] != "unsupported" || c["bundle_trust"] != "unconfigured" {
		t.Fatal(c)
	}
	if !strings.Contains(p.ok("history", "doctor", "--security"), "key_protection: unknown") {
		t.Fatal("unknown control")
	}
	p.configure("[evidence.trust]\nmatch = \"portable\"")
	if inspect()["committed_policy_match"] != "failed" {
		t.Fatal("ignored policy change")
	}
	p.write("veritrellis.toml", "SENTINEL_PRIVATE_INPUT")
	if out, err := p.vt("history", "doctor", "--security"); err == nil || out != "" || strings.Contains(err.Error(), "SENTINEL") {
		t.Fatal("configuration disclosure")
	}
}
