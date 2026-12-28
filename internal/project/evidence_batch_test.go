package project

import (
	"database/sql"
	"encoding/hex"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestEvidenceBatchAttribution(t *testing.T) {
	p := newSQLiteHistory(t)
	db, err := openDatabase(p.root, p.database, false)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT INTO requirement(id,source,source_key,title,body,line) VALUES(1,'spec','req','Req','',1);
		INSERT INTO criterion(id,requirement_id,source_key,title,body,line) VALUES(1,1,'check','Check','',1);
		CREATE TRIGGER skip_evidence BEFORE INSERT ON verification_evidence
		WHEN NEW.plan_hash='ignore' BEGIN SELECT RAISE(IGNORE); END`); err != nil {
		t.Fatal(err)
	}
	const n = evidenceBatchRows + 3
	plans := make([]VerificationPlan, n)
	results := make([]VerificationResult, n)
	facts := make([]capturedEvidence, n)
	for i := range plans {
		plans[i] = VerificationPlan{criterionID: 1, Revision: "commit", Selector: "shared", Profile: "test", Approval: fmt.Sprint(i), Command: []string{"test"}}
		results[i] = VerificationResult{Outcome: "PASSED", Duration: time.Duration(i) * time.Millisecond}
		facts[i].context = historyContext{plans[i].Approval, "portable", "strict"}
	}
	plans[n-2].Approval = "ignore"
	facts[n-2].context.Approval = "ignore"
	results[n-2].Outcome = "FAILED"
	write := func() error {
		return databaseTransaction(t.Context(), db, true, func(conn *sql.Conn) error {
			return insertGroupEvidence(t.Context(), conn, plans, results, facts)
		})
	}
	if err := write(); err == nil || !strings.Contains(err.Error(), "incomplete verification evidence batch") {
		t.Fatalf("ignored row in second batch: %v", err)
	}
	var count int
	if err := db.QueryRow("SELECT count(*) FROM verification_evidence").Scan(&count); err != nil || count != 0 {
		t.Fatalf("first batch survived rollback: %d, %v", count, err)
	}
	if _, err := db.Exec("DROP TRIGGER skip_evidence"); err != nil {
		t.Fatal(err)
	}
	// A single oversized command is stored separately without dropping adjacent rows.
	plans[1].Command = []string{strings.Repeat("x", historyBatchBytes+1)}
	if err := write(); err != nil {
		t.Fatal(err)
	}
	for i, result := range results {
		var uid, approval, outcome string
		var duration int
		if err := db.QueryRow("SELECT evidence_uid,plan_hash,result,duration_ms FROM verification_evidence WHERE id=?", result.ID).Scan(&uid, &approval, &outcome, &duration); err != nil {
			t.Fatal(err)
		}
		if token, err := hex.DecodeString(uid); err != nil || len(token) != 16 || uid != facts[i].uid || approval != plans[i].Approval || outcome != result.Outcome || duration != i {
			t.Fatalf("misattributed evidence %d: %s %s %s %d", i, uid, approval, outcome, duration)
		}
	}
	// SQLite is free to reorder returned rows. Simulate reversed order explicitly.
	for _, tc := range []struct {
		query string
		valid bool
	}{
		{"SELECT 7,'second' UNION ALL SELECT 9,'first'", true},
		{"SELECT 7,'second' UNION ALL SELECT 9,'second'", false},
		{"SELECT 7,'unknown'", false},
	} {
		rows, err := db.Query(tc.query)
		if err != nil {
			t.Fatal(err)
		}
		got := make([]VerificationResult, 2)
		err = assignEvidenceIDs(rows, map[string]int{"first": 0, "second": 1}, got)
		if (err == nil) != tc.valid || tc.valid && (got[0].ID != 9 || got[1].ID != 7) {
			t.Fatalf("assignment %s: %v %v", tc.query, got, err)
		}
	}
}
