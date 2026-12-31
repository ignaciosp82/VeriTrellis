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
		"UPDATE history_fact SET id=CAST(id AS BLOB) WHERE kind='group-v1'",
		"UPDATE history_fact SET kind=CAST(kind AS BLOB) WHERE kind='group-v1'",
		"INSERT INTO history_run_definition SELECT project,run,kind,'missing' FROM history_run_definition WHERE kind='template-v1'",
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
			// Allow a dangling reference only inside this rolled-back fixture.
			if _, err := conn.ExecContext(ctx, "PRAGMA defer_foreign_keys=ON"); err != nil {
				return err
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
				t.Errorf("accepted partial history after %s: %v", statement, err)
			}
			var cold templateCache
			if _, err := readSnapshot(ctx, conn, key, &cold); err == nil || cold.positions != nil {
				t.Errorf("invalid snapshot seeded cache after %s", statement)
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
			err = visitSnapshots(ctx, conn, []historyKey{first, second}, &templateCache{}, func(_ int, h historyModel) error {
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

// Use a disposable WAL fixture so a second connection can commit a same-size
// change while the visitor still owns the original SQLite snapshot.
func checkTemplateIsolation(t testing.TB, root string, keys []historyKey) {
	t.Helper()
	ctx := t.Context()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	writer, err := openDatabase(root, "history.db", false)
	must(err)
	defer writer.Close()
	var mode string
	must(writer.QueryRowContext(ctx, "PRAGMA journal_mode=WAL").Scan(&mode))
	if mode != "wal" {
		t.Fatalf("journal mode %s", mode)
	}
	reader, err := openReadOnlyDatabase(root, "history.db")
	must(err)
	defer reader.Close()
	reader.SetMaxOpenConns(1)
	exec := func(query string, args ...any) {
		t.Helper()
		must(historyWriteOne(writer.ExecContext(ctx, query, args...)))
	}
	var id string
	must(writer.QueryRowContext(ctx, "SELECT id FROM history_run_definition WHERE project=? AND run=? AND kind=?", keys[0].Project, keys[0].Run, compactDefinition).Scan(&id))
	var visited int
	reject := func(sequence []historyKey, expected int) {
		t.Helper()
		visited = 0
		err := visitHistoryRuns(ctx, reader, sequence, func(_ int, _ historyModel) error { visited++; return nil })
		if err == nil || visited != expected {
			t.Fatalf("damaged template: visited %d, want %d, err=%v", visited, expected, err)
		}
	}
	// SQLite treats BLOB and TEXT keys as distinct even with identical
	// bytes. A scan into a Go string would erase that distinction.
	exec(`INSERT INTO history_definition SELECT project,kind,CAST(id AS BLOB),zeroblob(length(payload))
 FROM history_definition WHERE project=? AND kind=? AND id=?`, keys[0].Project, compactDefinition, id)
	exec("UPDATE history_run_definition SET id=CAST(id AS BLOB) WHERE project=? AND run=? AND id=?", keys[1].Project, keys[1].Run, id)
	reject(keys, 1)
	// A byte-identical BLOB key must not seed reuse for the TEXT key.
	exec(`UPDATE history_definition SET payload=(SELECT payload FROM history_definition
 WHERE project=?1 AND kind=?2 AND id=?3) WHERE project=?1 AND kind=?2 AND id=CAST(?3 AS BLOB)`, keys[0].Project, compactDefinition, id)
	reject([]historyKey{keys[1], keys[0]}, 0)
	exec("UPDATE history_run_definition SET id=CAST(id AS TEXT) WHERE project=? AND run=? AND typeof(id)='blob'", keys[1].Project, keys[1].Run)
	exec("UPDATE history_run SET bytes=bytes+1 WHERE project=? AND run=?", keys[1].Project, keys[1].Run)
	reject(keys, 1)
	exec("UPDATE history_run SET bytes=bytes-1 WHERE project=? AND run=?", keys[1].Project, keys[1].Run)
	visited = 0
	must(visitHistoryRuns(ctx, reader, keys, func(i int, h historyModel) error {
		if len(h.Criteria) == 0 {
			t.Fatal("visitor mutation leaked")
		}
		visited++
		if i == 0 {
			clear(h.Criteria)
			exec("UPDATE history_definition SET payload=zeroblob(length(payload)) WHERE project=? AND kind=? AND id=?", keys[0].Project, compactDefinition, id)
		}
		return nil
	}))
	if visited != 2 {
		t.Fatalf("visited %d snapshots", visited)
	}
	reject(keys, 0)
}

// Reverse the SQL scan after preparing a batch in process order. The
// identity fallback must accept shared observations and still reject damage.
func checkReversedLinks(t testing.TB, db *sql.DB, key historyKey) {
	t.Helper()
	ctx := t.Context()
	rollback := errors.New("undo reordered link fault")
	err := databaseTransaction(ctx, db, true, func(conn *sql.Conn) error {
		var cache templateCache
		want, err := readSnapshot(ctx, conn, key, &cache)
		if err != nil {
			return err
		}
		if len(cache.links) != len(want.Evidence) || len(cache.links) == 0 {
			t.Fatal("missing link batch")
		}
		if _, err := conn.ExecContext(ctx, "PRAGMA reverse_unordered_selects=ON"); err != nil {
			return err
		}
		defer func() {
			if _, err := conn.ExecContext(ctx, "PRAGMA reverse_unordered_selects=OFF"); err != nil {
				t.Error(err)
			}
		}()
		got, err := readSnapshot(ctx, conn, key, &cache)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("reversed replay mismatch: %v", err)
		}
		if err := historyWriteOne(conn.ExecContext(ctx, "UPDATE verification_evidence SET selector='bad' WHERE id=(SELECT min(id) FROM history_compact_link)")); err != nil {
			return err
		}
		if _, err := readSnapshot(ctx, conn, key, &cache); err == nil {
			t.Fatal("accepted reordered corrupt link")
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatal(err)
	}
}
