package project

import (
	"database/sql"
	"errors"
	"reflect"
	"testing"
)

// Corrupt only the fixture inside a transaction. Roll back each fault, then
// read again so an unrelated connection or schema failure cannot pass.
func checkCompactCorruption(t testing.TB, db *sql.DB, key historyKey) {
	t.Helper()
	ctx := t.Context()
	rollback := errors.New("undo test fault")
	for _, statement := range []string{
		"UPDATE history_fact SET payload=zeroblob(length(payload)) WHERE kind='group-v1'",
		"UPDATE history_definition SET payload=zeroblob(length(payload)) WHERE kind='template-v1'",
		"DELETE FROM history_compact_link",
		"UPDATE verification_evidence SET selector='swapped'",
		"UPDATE verification_evidence SET criterion_id=2 WHERE criterion_id=1",
		"UPDATE requirement SET external_id='BAD' WHERE id=1",
		"UPDATE verification_evidence SET profile='other'",
		"UPDATE verification_evidence SET plan_hash='wrong'",
		"UPDATE verification_evidence SET context_portable='wrong'",
		"UPDATE verification_evidence SET context_strict='wrong'",
		"UPDATE verification_evidence SET imported_from='unexpected' WHERE id=2",
		"UPDATE history_run SET records=3",
	} {
		err := databaseTransaction(ctx, db, true, func(conn *sql.Conn) error {
			var cache templateCache
			first, err := readSnapshot(ctx, conn, key, &cache)
			if err != nil {
				return err
			}
			clear(first.Criteria)
			first.Runs[key.Run].Selection[0].CaseID = "poison"
			second, err := readSnapshot(ctx, conn, key, &cache)
			if err != nil {
				return err
			}
			if len(second.Criteria) == 0 || second.Runs[key.Run].Selection[0].CaseID == "poison" {
				t.Fatal("shared mutable state")
			}
			res, err := conn.ExecContext(ctx, statement)
			if err != nil {
				return err
			}
			if n, err := res.RowsAffected(); err != nil || n < 1 {
				t.Fatalf("fault not applied: %s (%d %v)", statement, n, err)
			}
			h, err := readSnapshot(ctx, conn, key, &cache)
			if err == nil || !reflect.DeepEqual(h, historyModel{}) {
				t.Fatalf("accepted partial history after %s: %v", statement, err)
			}
			return rollback
		})
		if !errors.Is(err, rollback) {
			t.Fatal(err)
		}
	}
	if err := databaseTransaction(ctx, db, true, func(conn *sql.Conn) error {
		_, err := loadHistoryRun(ctx, conn, key)
		return err
	}); err != nil {
		t.Fatal(err)
	}
}

func TestHistoryConnectionReuse(t *testing.T) {
	p := newSQLiteHistory(t)
	db, err := openDatabase(p.root, p.database, false)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	for _, write := range []bool{false, true, false} {
		err := databaseTransaction(t.Context(), db, write, func(conn *sql.Conn) error {
			var flag int
			if err := conn.QueryRowContext(t.Context(), "PRAGMA query_only").Scan(&flag); err != nil {
				return err
			}
			if (flag == 0) != write {
				t.Fatalf("write=%v query_only=%d", write, flag)
			}
			if write {
				_, err := conn.ExecContext(t.Context(), "UPDATE project SET name=name")
				return err
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
