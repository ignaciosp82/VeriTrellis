package project

import (
	"encoding/binary"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// Even when SQLite returns no statement error, the entire run must roll
// back if a later batch or a membership insert silently drops a row.
func TestHistoryShortBatchRollback(t *testing.T) {
	for _, tc := range []struct {
		table, operation string
		after            int
	}{
		{"history_fact", "INSERT", 128},
		{"history_assignment", "INSERT", 2},
		{"history_run_definition", "INSERT", 0},
		{"history_run", "UPDATE", 1},
	} {
		t.Run(tc.table, func(t *testing.T) {
			p := newSQLiteHistory(t)
			ctx := t.Context()
			key := historyKey{"project", "run"}
			h := mixedHistory(t)
			for i := 0; i < 140; i++ {
				h.Reviews[fmt.Sprint(i)] = h.Reviews["review"]
			}
			db, err := openDatabase(p.root, p.database, false)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			if _, err := db.Exec(fmt.Sprintf(`CREATE TRIGGER skip_row BEFORE %s ON %s
    WHEN (SELECT count(*) FROM %s) = %d BEGIN SELECT RAISE(IGNORE); END`, tc.operation, tc.table, tc.table, tc.after)); err != nil {
				t.Fatal(err)
			}
			if err := p.publishRun(ctx, key, h); err == nil {
				t.Fatal("short write committed")
			}
			for _, table := range []string{"history_run", "history_definition", "history_run_definition", "history_fact", "history_assignment"} {
				var n int
				if err := db.QueryRow("SELECT count(*) FROM " + table).Scan(&n); err != nil || n != 0 {
					t.Fatalf("%s after rollback: count=%d err=%v", table, n, err)
				}
			}
			if _, err := db.Exec("DROP TRIGGER skip_row"); err != nil {
				t.Fatal(err)
			}
			if err := p.publishRun(ctx, key, h); err != nil {
				t.Fatal(err)
			}
			if got, err := p.readRun(ctx, key); err != nil || !reflect.DeepEqual(got.Reviews, h.Reviews) {
				t.Fatalf("incomplete retry: %v", err)
			}
		})
	}
}

// Recompute the row checksum so a failed read exercises framing, not just
// the checksum guard. Trailing bytes leave the original JSON unchanged.
func TestHistoryCompressedFrameCorruption(t *testing.T) {
	p := newSQLiteHistory(t)
	ctx := t.Context()
	key := historyKey{"project", "run"}
	h := mixedHistory(t)
	review := h.Reviews["review"]
	review.Reviewer = strings.Repeat("reviewer", 1024)
	h.Reviews["review"] = review
	if err := p.publishRun(ctx, key, h); err != nil {
		t.Fatal(err)
	}
	db, err := openDatabase(p.root, p.database, false)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	const where = " WHERE kind='review' AND id='review'"
	var frame []byte
	if err := db.QueryRow("SELECT payload FROM history_fact" + where).Scan(&frame); err != nil {
		t.Fatal(err)
	}
	if len(frame) < 7 || frame[0] != 1 || frame[1] != 'Z' {
		t.Fatal("expected compressed review")
	}
	for _, tc := range []struct {
		name   string
		damage func([]byte) []byte
	}{
		{"truncated trailer", func(b []byte) []byte { return b[:len(b)-1] }},
		{"trailing byte", func(b []byte) []byte { return append(b, 0) }},
		{"unknown codec", func(b []byte) []byte { b[0]++; return b }},
		{"overexpansion", func(b []byte) []byte { binary.BigEndian.PutUint32(b[2:], binary.BigEndian.Uint32(b[2:])-1); return b }},
		{"oversized declaration", func(b []byte) []byte { binary.BigEndian.PutUint32(b[2:], historyMaxPayload+1); return b }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			damaged := tc.damage(append([]byte(nil), frame...))
			if _, err := db.Exec("UPDATE history_fact SET payload=?,checksum=?"+where, damaged, historyChecksum(key, "review", "review", damaged)); err != nil {
				t.Fatal(err)
			}
			if got, err := p.readRun(ctx, key); err == nil || !reflect.DeepEqual(got, historyModel{}) {
				t.Fatalf("returned corrupt or partial history: %v", err)
			}
		})
	}
}
