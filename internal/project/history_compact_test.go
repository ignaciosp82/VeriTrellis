package project

import (
	"database/sql"
	"encoding/json"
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
		"UPDATE history_compact_link SET result=(SELECT max(id) FROM history_compact_link) WHERE id=(SELECT min(id) FROM history_compact_link)",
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
			var cold templateCache
			if _, err := readSnapshot(ctx, conn, key, &cold); err == nil || cold.positions != nil {
				t.Fatalf("invalid snapshot seeded cache after %s", statement)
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

func checkSequentialCorruption(t testing.TB, db *sql.DB, first, second historyKey) {
	t.Helper()
	ctx := t.Context()
	rollback := errors.New("undo invalid timing")
	for _, damage := range []func(*historyRun){
		func(r *historyRun) { r.Attempt = 0 },
		func(r *historyRun) { r.Ended = r.Started.Add(-1) },
	} {
		err := databaseTransaction(ctx, db, true, func(conn *sql.Conn) error {
			var memo templateCache
			if _, err := readSnapshot(ctx, conn, first, &memo); err != nil {
				return err
			}
			header, err := readHistoryHeader(ctx, conn, second)
			if err != nil {
				return err
			}
			previous, err := readHistoryHeader(ctx, conn, first)
			if err != nil {
				return err
			}
			if memo.positions == nil || !reflect.DeepEqual(header.manifest, previous.manifest) {
				t.Fatal("expected shared template")
			}
			if _, err := readSnapshot(ctx, conn, second, &memo); err != nil {
				return err
			}
			damage(&header.run)
			raw, err := json.Marshal(header.run)
			if err != nil {
				return err
			}
			sum := historyChecksum(second, "header", string(header.manifest), raw)
			if _, err := conn.ExecContext(ctx, "UPDATE history_run SET metadata=?,checksum=?,bytes=bytes-length(metadata)+? WHERE project=? AND run=?", raw, sum, len(raw), second.Project, second.Run); err != nil {
				return err
			}
			if _, err := readHistoryHeader(ctx, conn, second); err != nil {
				return err
			}
			visited := 0
			err = visitHistoryRuns(ctx, conn, []historyKey{first, second}, func(_ int, h historyModel) error {
				visited++
				clear(h.Criteria)
				return nil
			})
			if err == nil || visited != 1 {
				t.Fatalf("invalid timing: visited=%d err=%v", visited, err)
			}
			return rollback
		})
		if !errors.Is(err, rollback) {
			t.Fatal(err)
		}
	}
}

// Compare both reconstruction paths before SQL link checks so a bad
// observation cannot be masked by a later attribution failure.
func checkPositionReplay(t testing.TB, db *sql.DB, key historyKey) {
	t.Helper()
	ctx := t.Context()
	err := databaseTransaction(ctx, db, false, func(conn *sql.Conn) error {
		var cache templateCache
		if _, err := readSnapshot(ctx, conn, key, &cache); err != nil {
			return err
		}
		header, err := readHistoryHeader(ctx, conn, key)
		if err != nil {
			return err
		}
		replay := func(c compactRead) (historyModel, error) {
			h := historyModel{ProjectID: key.Project, CurrentScope: key.Run, Runs: map[string]historyRun{key.Run: header.run}}
			err := c.restore(key, &h)
			return h, err
		}
		// The first case was unobserved. The last two share one selector.
		template := cache.value.clone()
		template.ContextIDs[0] = ""
		attempt := func() groupAttempts {
			return groupAttempts{Revision: "next", UIDs: []string{"a", "b", "c", "d", "e", "f", "g", "h"},
				Outcomes: []string{"", "FAILED", "ERROR", "TIMEOUT", "SKIPPED", "PASSED", "FAILED", "FAILED"}}
		}
		base := compactRead{loaded: true, process: "a", template: template, attempts: attempt()}
		if _, err := replay(base); err != nil {
			return err
		}
		base.remember(&cache, key.Project)
		for _, test := range []struct {
			name   string
			change func(*groupAttempts)
			valid  bool
		}{
			{"different attempt", func(a *groupAttempts) { a.Outcomes[6], a.Outcomes[7] = "PASSED", "PASSED" }, true},
			{"missing context", func(a *groupAttempts) { a.Outcomes[0] = "PASSED" }, false},
			{"missing outcome", func(a *groupAttempts) { a.Outcomes[1] = "" }, false},
			{"shared disagreement", func(a *groupAttempts) { a.Outcomes[7] = "PASSED" }, false},
			{"shared missing", func(a *groupAttempts) { a.Outcomes[6], a.Outcomes[7] = "", "" }, false},
			{"unknown outcome", func(a *groupAttempts) { a.Outcomes[1] = "UNKNOWN" }, false},
			{"duplicate identity", func(a *groupAttempts) { a.UIDs[2] = "a" }, false},
			{"negative duration", func(a *groupAttempts) { a.Duration = -1 }, false},
			{"empty revision", func(a *groupAttempts) { a.Revision = "" }, false},
		} {
			c := base
			c.attempts = attempt()
			test.change(&c.attempts)
			want, cold := replay(c)
			c.positions = cache.positions
			got, warm := replay(c)
			if (cold == nil) != test.valid || (warm == nil) != test.valid || test.valid && !reflect.DeepEqual(got, want) {
				t.Fatalf("%s: cold=%v warm=%v", test.name, cold, warm)
			}
		}
		// In the reverse direction, matching outcomes must not turn
		// an unobserved shared selector into evidence without contexts.
		base.template.ContextIDs[6], base.template.ContextIDs[7] = "", ""
		base.attempts.Outcomes[6], base.attempts.Outcomes[7] = "", ""
		if _, err := replay(base); err != nil {
			return err
		}
		base.remember(&cache, key.Project)
		base.positions = cache.positions
		if _, err := replay(base); err != nil {
			return err
		}
		base.attempts.Outcomes[6], base.attempts.Outcomes[7] = "PASSED", "PASSED"
		if _, err := replay(base); err == nil {
			t.Fatal("accepted shared observations without contexts")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
