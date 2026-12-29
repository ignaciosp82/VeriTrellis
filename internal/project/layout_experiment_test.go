//go:build vt_history17

package project

import (
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"
)

func TestNativeShortKey(t *testing.T) {
	ctx := t.Context()
	p := newSQLiteHistory(t)
	db, err := openDatabase(p.root, p.database, false)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.Exec(q, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO requirement(id,source,source_key,title,body,line) VALUES(1,'spec','req','Req','',1);
 INSERT INTO criterion(id,requirement_id,source_key,title,body,line) VALUES(1,1,'check','Check','',1)`)
	var wr int
	if err := db.QueryRow("SELECT wr FROM pragma_table_list WHERE name='verification_evidence'").Scan(&wr); err != nil || wr != 1 {
		t.Fatalf("expected WITHOUT ROWID: %d %v", wr, err)
	}
	write := func(n int, abort bool) error {
		return databaseTransaction(ctx, db, true, func(conn *sql.Conn) error {
			plans := make([]VerificationPlan, n)
			results := make([]VerificationResult, n)
			for i := range plans {
				plans[i] = VerificationPlan{criterionID: 1, Revision: "commit", Selector: "shared", Profile: "test", Command: []string{"test"}}
				results[i].Outcome = "PASSED"
			}
			if err := insertGroupEvidence(ctx, conn, plans, results, make([]capturedEvidence, n)); err != nil {
				return err
			}
			for i, r := range results {
				if r.ID <= 0 || i > 0 && r.ID != results[i-1].ID+1 {
					return fmt.Errorf("wrong ID at %d: %d", i, r.ID)
				}
			}
			if abort {
				return errDryRun
			}
			return nil
		})
	}
	const size = evidenceBatchRows + 1
	if err := write(size, true); !errors.Is(err, errDryRun) {
		t.Fatal(err)
	}
	start := make(chan struct{})
	done := make(chan error, 2)
	for range 2 {
		go func() { <-start; done <- write(size, false) }()
	}
	close(start)
	for range 2 {
		if err := <-done; err != nil {
			t.Error(err)
		}
	}
	var count, last int
	if err := db.QueryRow("SELECT count(*),max(id) FROM verification_evidence").Scan(&count, &last); err != nil || count != 2*size || last != count {
		t.Fatalf("count=%d max=%d err=%v", count, last, err)
	}
	exec("UPDATE verification_evidence SET id=? WHERE id=1", int64(math.MaxInt64-1))
	exhausted := func(n int) {
		t.Helper()
		if err := write(n, false); err == nil || !strings.Contains(err.Error(), "range exhausted") {
			t.Fatalf("expected overflow rejection: %v", err)
		}
	}
	exhausted(2)
	if err := write(1, false); err != nil {
		t.Fatal(err)
	}
	exhausted(1)
	if err := db.QueryRow("SELECT count(*) FROM verification_evidence").Scan(&count); err != nil || count != 2*size+1 {
		t.Fatalf("partial overflow write: %d %v", count, err)
	}
}

func TestNativeRejectProduction(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	db, err := openDatabase(dir, "existing.db", true)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec("PRAGMA application_id=0x5654524c; PRAGMA user_version=16"); err != nil {
		t.Fatal(err)
	}
	if err := initializeDatabase(ctx, dir, "existing.db", "demo"); err == nil || !strings.Contains(err.Error(), "does not belong") {
		t.Fatalf("expected production database rejection: %v", err)
	}
	var version, owner int
	if err := db.QueryRow("SELECT user_version,application_id FROM pragma_user_version,pragma_application_id").Scan(&version, &owner); err != nil || version != 16 || owner != 0x5654524c {
		t.Fatalf("changed database: %d %d %v", version, owner, err)
	}
}
