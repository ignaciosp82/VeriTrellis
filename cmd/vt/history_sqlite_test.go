package main

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
)

func TestHistoryAtomicVerification(t *testing.T) {
	p := newRequestProject(t, "")
	approval := approveAll(t, p)
	db, err := sql.Open("sqlite", filepath.ToSlash(filepath.Join(p.root, ".veritrellis", "state.db")))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	count := func(query string, want int) {
		t.Helper()
		var n int
		if err := db.QueryRow("SELECT count(*) FROM " + query).Scan(&n); err != nil || n != want {
			t.Fatalf("%s: got %d want %d: %v", query, n, want, err)
		}
	}
	// Fail after the compatibility insert. No command retry or half-written run.
	if _, err := db.Exec("CREATE TRIGGER stop_history BEFORE INSERT ON history_fact BEGIN SELECT RAISE(ABORT,'history fault'); END"); err != nil {
		t.Fatal(err)
	}
	out, err := p.vt("verify", "--all", "--approve", approval)
	if err == nil || !strings.Contains(err.Error()+out, "history fault") {
		t.Fatalf("expected injected failure: %v %s", err, out)
	}
	count("verification_evidence", 0)
	count("history_run", 0)
	count("history_definition", 0)
	count("history_fact", 0)
	if _, err := db.Exec("DROP TRIGGER stop_history"); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 2; i++ {
		out, err = p.vt("verify", "--all", "--approve", approval)
		if err == nil || !strings.Contains(out, "Ran 2 distinct check commands") {
			t.Fatalf("mixed batch %v %s", err, out)
		}
		count("history_run", i)
		count("history_fact WHERE kind='process'", 2*i)
		count("history_fact WHERE kind='result'", 2*i)
		count("history_fact f JOIN verification_evidence e ON f.id=e.evidence_uid WHERE f.kind='evidence'", 2*i)
		count("verification_evidence", 2*i)
		count("pragma_foreign_key_check", 0)
	}
}
