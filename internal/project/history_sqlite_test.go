package project

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func newSQLiteHistory(t *testing.T) sqliteHistory {
	t.Helper()
	p := sqliteHistory{t.TempDir(), "history.db"}
	if err := initializeDatabase(t.Context(), p.root, p.database, "project"); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestSQLiteHistoryContract(t *testing.T) {
	historyContract(t, newSQLiteHistory(t))
}

func TestSQLiteHistoryBounds(t *testing.T) {
	key := historyKey{"project", "run"}
	ctx := t.Context()
	p := newSQLiteHistory(t)
	if _, err := p.readRun(ctx, key); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("missing run: %v", err)
	}
	h := mixedHistory(t)
	long := strings.Repeat("x", historyMaxKey+1)
	h.Evidence[long] = h.Evidence["one"]
	delete(h.Evidence, "one")
	if err := p.publishRun(ctx, key, h); !errors.Is(err, errHistoryLimit) {
		t.Fatalf("oversized evidence ID: %v", err)
	}
	if _, err := p.readRun(ctx, key); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("partial publish: %v", err)
	}
	for _, test := range []struct{ name, query string }{
		{"records", fmt.Sprintf("UPDATE history_run SET records=%d", historyMaxRecords+1)},
		{"total bytes", fmt.Sprintf("UPDATE history_run SET bytes=%d", historyMaxBytes+1)},
		{"payload", fmt.Sprintf("UPDATE history_fact SET payload=zeroblob(%d) WHERE kind='process'", historyMaxPayload+1)},
		{"missing", "DELETE FROM history_fact WHERE kind='review'"},
		{"future", fmt.Sprintf("PRAGMA user_version=%d", schemaVersion+1)},
		{"altered completion time", "UPDATE history_run SET metadata=CAST(replace(CAST(metadata AS TEXT),'00:00:03','00:00:04') AS BLOB)"},
		{"same size result corruption", "UPDATE history_fact SET payload=CAST(replace(CAST(payload AS TEXT),'PASSED','FAILED') AS BLOB) WHERE kind='result' AND id='pass'"},
		{"unknown kind", "UPDATE history_fact SET kind='other' WHERE kind='review'"},
	} {
		t.Run(test.name, func(t *testing.T) {
			p := newSQLiteHistory(t)
			if err := p.publishRun(ctx, key, mixedHistory(t)); err != nil {
				t.Fatal(err)
			}
			db, err := openDatabase(p.root, p.database, false)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			if _, err := db.Exec(test.query); err != nil {
				t.Fatal(err)
			}
			if got, err := p.readRun(ctx, key); err == nil || got.ProjectID != "" {
				t.Fatalf("returned incomplete run: %v", err)
			}
		})
	}
}

func TestSQLiteHistoryExtension(t *testing.T) {
	ctx := t.Context()
	p := newSQLiteHistory(t)
	key := historyKey{"project", "run"}
	first := mixedHistory(t)
	r := first.Runs[key.Run]
	r.Partial = true
	first.Runs[key.Run] = r
	first.Processes["launch"] = historyProcess{RunID: key.Run, Checks: r.Selection[:2]}
	delete(first.Results, "fail")
	delete(first.Evidence, "three")
	if err := p.publishRun(ctx, key, first); err != nil {
		t.Fatal(err)
	}
	db, err := openDatabase(p.root, p.database, false)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	extend := func(delta historyModel) error {
		return databaseTransaction(ctx, db, true, func(conn *sql.Conn) error {
			return storeHistoryRun(ctx, conn, key, delta, true)
		})
	}
	delta := mixedHistory(t)
	delta.Processes = map[string]historyProcess{"next": {RunID: key.Run, Checks: r.Selection[2:]}}
	delete(delta.Results, "pass")
	fail := delta.Results["fail"]
	fail.ProcessID = "next"
	delta.Results["fail"] = fail
	delete(delta.Evidence, "one")
	delete(delta.Evidence, "two")
	changed := delta.Runs[key.Run]
	changed.Attempt++
	delta.Runs[key.Run] = changed
	if extend(delta) == nil {
		t.Fatal("retargeted partial run")
	}
	changed.Attempt--
	delta.Runs[key.Run] = changed
	if err := extend(delta); err != nil {
		t.Fatal(err)
	}
	if extend(delta) == nil {
		t.Fatal("extended finished run")
	}
	got, err := p.readRun(ctx, key)
	if err != nil || len(got.Evidence) != 3 || len(got.Processes) != 2 || got.Runs[key.Run].Partial {
		t.Fatalf("extension: %v %+v", err, got)
	}
}

func TestSQLiteHistoryCorruptSharedDefinition(t *testing.T) {
	ctx := t.Context()
	p := newSQLiteHistory(t)
	h := mixedHistory(t)
	key := historyKey{"project", "run"}
	if err := p.publishRun(ctx, key, h); err != nil {
		t.Fatal(err)
	}
	db, err := openDatabase(p.root, p.database, false)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec("UPDATE history_definition SET payload=x'7B7D' WHERE kind='criterion'"); err != nil {
		t.Fatal(err)
	}
	if _, err := p.readRun(ctx, key); err == nil {
		t.Fatal("read corrupted definition")
	}
	second := historyKey{"project", "retry"}
	h.Runs[second.Run] = h.Runs[key.Run]
	delete(h.Runs, key.Run)
	launch := h.Processes["launch"]
	launch.RunID = second.Run
	h.Processes["launch"] = launch
	if err := validateSnapshot(second, h); err != nil {
		t.Fatal(err)
	}
	if err := p.publishRun(ctx, second, h); err == nil {
		t.Fatal("referenced corrupted definition")
	}
	if _, err := p.readRun(ctx, second); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("new run was not rolled back: %v", err)
	}
}

func TestHistoryMigrationKeyset(t *testing.T) {
	p := newSQLiteHistory(t)
	ctx := t.Context()
	db, err := openDatabase(p.root, p.database, false)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	// A bound integer sentinel would become text and skip this first project.
	// The broken manifest must be detected even when it sorts before "-1".
	if _, err := db.Exec(dropLinks + ` PRAGMA user_version=13;
 INSERT INTO history_run(project,run,current_scope,metadata,checksum,manifest,records,bytes)
 VALUES('!first','id','s',x'7b7d',zeroblob(32),zeroblob(32),0,2)`); err != nil {
		t.Fatal(err)
	}
	if err := initializeDatabase(ctx, p.root, p.database, "project"); err == nil || !strings.Contains(err.Error(), "checksum") {
		t.Fatalf("invalid run skipped: %v", err)
	}
	var version int
	if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil || version != 13 {
		t.Fatalf("failed upgrade: %d %v", version, err)
	}
}

// Inspect the actual projection before checksums or JSON decoding can mask a
// size check failure. A small bound exercises both tables without large blobs.
func TestSnapshotPayloadProjection(t *testing.T) {
	ctx := t.Context()
	p := newSQLiteHistory(t)
	key := historyKey{"project", "run"}
	if err := p.publishRun(ctx, key, mixedHistory(t)); err != nil {
		t.Fatal(err)
	}
	db, err := openDatabase(p.root, p.database, false)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, tc := range []struct {
		value any
		want  string
	}{
		{[]byte("abcd"), "abcd"},
		{[]byte("abcde"), ""},
		{"éé", "éé"},
		{"ééx", ""},
		{"a\x00bcd", ""},
	} {
		for _, table := range []string{"history_fact", "history_definition"} {
			if _, err := db.ExecContext(ctx, "UPDATE "+table+" SET payload=?", tc.value); err != nil {
				t.Fatal(err)
			}
		}
		rows, err := db.QueryContext(ctx, snapshotRecordsSQL, historyMaxKey, 4, key.Project, key.Run, historyMaxRecords, "")
		if err != nil {
			t.Fatal(err)
		}
		seen := map[bool]bool{}
		for rows.Next() {
			var shared bool
			var kind, id string
			var payload, checksum []byte
			var stored int
			if err := rows.Scan(&shared, &kind, &id, &payload, &checksum, &stored); err != nil {
				t.Fatal(err)
			}
			seen[shared] = true
			if string(payload) != tc.want || (tc.want == "" && payload != nil) {
				t.Fatalf("shared=%v value=%q payload=%q", shared, tc.value, payload)
			}
		}
		if err := rows.Err(); err != nil || len(seen) != 2 {
			t.Fatalf("expected facts and definitions: %v %v", seen, err)
		}
	}
}
