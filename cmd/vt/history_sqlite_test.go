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

func TestHistoryBackfill(t *testing.T) {
	p := newRequestProject(t, "")
	out, err := p.vt("verify", "--all", "--approve", approveAll(t, p))
	if err == nil || !strings.Contains(out, "Ran 2 distinct check commands") {
		t.Fatalf("expected mixed run: %s %v", out, err)
	}
	db, err := sql.Open("sqlite", filepath.ToSlash(filepath.Join(p.root, ".veritrellis", "state.db")))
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
	scalar := func(query string) string {
		t.Helper()
		var n string
		if err := db.QueryRow(query).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	const links = "SELECT group_concat(uid||':'||project||':'||run||':'||process||':'||result,',' ORDER BY uid) FROM history_evidence_link"
	original := scalar(links)
	if scalar("SELECT count(*) FROM history_automated WHERE history_run IS NOT NULL") != "2" {
		t.Fatal("missing fresh links")
	}
	const v13 = `DROP VIEW history_manual; DROP VIEW history_automated; DROP TABLE history_compact_link; DROP TABLE history_compact_group; DROP TABLE history_evidence_link; DROP INDEX history_evidence_lookup; PRAGMA user_version=13;`
	exec(v13)
	before := p.ok("status", "--format", "json")
	history := p.ok("history", "ORD-001")
	if scalar("PRAGMA user_version") != "13" {
		t.Fatal("read upgraded database")
	}
	// Fail after creating the bridge, then retry from a new connection.
	exec("CREATE TABLE history_manual(block INTEGER)")
	if _, err := p.vt("init"); err == nil || !strings.Contains(err.Error(), "history_manual") {
		t.Fatalf("missing migration failure: %v", err)
	}
	if scalar("PRAGMA user_version") != "13" || scalar("SELECT count(*) FROM sqlite_schema WHERE name='history_evidence_link'") != "0" {
		t.Fatal("partial migration")
	}
	exec("DROP TABLE history_manual")
	p.ok("init")
	if scalar(links) != original || before != p.ok("status", "--format", "json") || history != p.ok("history", "ORD-001") {
		t.Fatal("evidence changed on upgrade")
	}
	exec(v13)
	exec("UPDATE verification_evidence SET imported_from='bundle' WHERE result='PASSED'; UPDATE verification_evidence SET plan_hash='different' WHERE result='FAILED'")
	p.ok("init")
	if scalar("SELECT count(*) FROM history_automated WHERE history_run IS NULL AND history_process IS NULL") != "2" {
		t.Fatal("guessed association")
	}
}
