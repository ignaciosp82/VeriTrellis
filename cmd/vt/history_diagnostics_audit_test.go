package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// The same damaged header must be invisible in another project and fatal in
// this project. Neither path should migrate an older database or leak totals.
func TestHistoryDiagnosticsProjectIsolation(t *testing.T) {
	p := newRequestProject(t, "")
	path := filepath.Join(p.root, ".veritrellis", "state.db")
	db, err := sql.Open("sqlite", filepath.ToSlash(path))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	exec := func(query string) {
		t.Helper()
		if _, err := db.Exec(query); err != nil {
			t.Fatal(err)
		}
	}
	snapshot := func() []byte {
		t.Helper()
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	exec(`PRAGMA user_version=14;
 INSERT INTO history_run(project,run,current_scope,metadata,checksum,manifest,records,bytes)
 VALUES('foreign','damaged','scope',x'7b7d',zeroblob(32),zeroblob(32),0,2)`)
	before := snapshot()
	for _, verb := range []string{"status", "stats"} {
		out := p.ok("history", verb, "--format", "json")
		var fields map[string]json.RawMessage
		if err := json.Unmarshal([]byte(out), &fields); err != nil {
			t.Fatal(err)
		}
		if string(fields["runs"]) != "0" || string(fields["pending_records"]) != "null" || string(fields["schema_version"]) != "14" {
			t.Fatalf("unexpected %s output: %s", verb, out)
		}
	}
	if !bytes.Equal(before, snapshot()) {
		t.Fatal("diagnostics modified older database")
	}
	exec("UPDATE history_run SET project=(SELECT uid FROM history_local_project)")
	before = snapshot()
	for _, verb := range []string{"status", "stats"} {
		for _, format := range []string{"text", "json"} {
			if out, err := p.vt("history", verb, "--format", format); err == nil || out != "" {
				t.Fatalf("%s %s reported damaged history: %q, err=%v", verb, format, out, err)
			}
		}
	}
	if !bytes.Equal(before, snapshot()) {
		t.Fatal("failed diagnostics modified database")
	}
}
