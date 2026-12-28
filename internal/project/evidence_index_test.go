package project

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// historyDatabase creates a project database with the given number of criteria and
// automated and manual evidence rows spread across them. Rows are recorded in an
// order that differs from their IDs, as imported bundles are, and some share a
// timestamp so the ID must break the tie.
func historyDatabase(tb testing.TB, path string, criteria, automated, manual int) *sql.DB {
	tb.Helper()
	ctx := context.Background()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		tb.Fatal(err)
	}
	conn, err := db.Conn(ctx)
	if err != nil {
		tb.Fatal(err)
	}
	defer conn.Close()
	if err := migrate(ctx, conn, "demo"); err != nil {
		tb.Fatal(err)
	}
	statements := []string{"BEGIN",
		`INSERT INTO requirement(id,source,source_key,external_id,title,body,line) VALUES(1,'native','REQ-001','REQ-001','t','b',1)`}
	for i := 1; i <= criteria; i++ {
		statements = append(statements, fmt.Sprintf(
			`INSERT INTO criterion(id,requirement_id,source_key,external_id,title,body,line) VALUES(%d,1,'AC-%d','AC-%d','t','b',%d)`, i, i, i, i))
	}
	stamp := func(i int) string {
		// Every third row repeats the previous timestamp; the rest jump backwards and forwards.
		step := (i * 7919) % 100000
		if i%3 == 0 {
			step = ((i - 1) * 7919) % 100000
		}
		return fmt.Sprintf("2026-12-%02dT%02d:%02d:%02d.%03dZ", 1+step%20, step%24, step%60, (step/60)%60, step%1000)
	}
	for i := 1; i <= automated; i++ {
		statements = append(statements, fmt.Sprintf(`INSERT INTO verification_evidence
			(criterion_id,revision,selector,profile,plan_hash,environment_hash,command_json,result,duration_ms,recorded_at,evidence_uid)
			VALUES(%d,'rev','check','default','plan','env','[]','%s',1,'%s','a%d')`,
			1+i%criteria, []string{"PASSED", "FAILED"}[i%2], stamp(i), i))
	}
	for i := 1; i <= manual; i++ {
		statements = append(statements, fmt.Sprintf(`INSERT INTO manual_evidence
			(criterion_id,revision,context_hash,author,description,result,recorded_at,evidence_uid)
			VALUES(%d,'rev','ctx','qa','review','%s','%s','m%d')`,
			1+i%criteria, []string{"PASSED", "FAILED"}[i%2], stamp(i), i))
	}
	statements = append(statements, "COMMIT")
	if _, err := conn.ExecContext(ctx, strings.Join(statements, ";\n")); err != nil {
		tb.Fatal(err)
	}
	return db
}

// dropEvidenceIndexes returns a database to schema 9, which had no evidence lookup indexes.
func dropEvidenceIndexes(tb testing.TB, db *sql.DB) {
	tb.Helper()
	if _, err := db.Exec(`DROP INDEX verification_evidence_criterion_time;
		DROP INDEX manual_evidence_criterion_time; ALTER TABLE verification_evidence DROP COLUMN mutation_json; ` + dropHistorySchema + ` DROP TABLE agent_request; PRAGMA user_version = 9`); err != nil {
		tb.Fatal(err)
	}
}

func readHistory(tb testing.TB, db *sql.DB, criteria int) []CriterionDetails {
	tb.Helper()
	ctx := context.Background()
	rows := make([]CriterionDetails, criteria)
	for i := range rows {
		rows[i].rowID = int64(i + 1)
	}
	err := databaseTransaction(ctx, db, false, func(conn *sql.Conn) error {
		version, err := databaseVersion(ctx, conn, false)
		if err != nil {
			return err
		}
		return readCriterionHistory(ctx, conn, version, rows)
	})
	if err != nil {
		tb.Fatal(err)
	}
	return rows
}

func queryPlan(t *testing.T, db *sql.DB, query string) string {
	t.Helper()
	rows, err := db.Query("EXPLAIN QUERY PLAN "+query, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var steps []string
	for rows.Next() {
		var id, parent, unused int
		var detail string
		if err := rows.Scan(&id, &parent, &unused, &detail); err != nil {
			t.Fatal(err)
		}
		steps = append(steps, detail)
	}
	return strings.Join(steps, "; ")
}

// TestEvidenceLookupIndex upgrades a schema 9 database, checks that evidence lookups
// use the new indexes without a temporary sort, and that every reader still returns
// evidence newest first by recording time and then ID, as before the upgrade.
func TestEvidenceLookupIndex(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "vt.db")
	db := historyDatabase(t, path, 7, 300, 300)
	defer func() { db.Close() }()
	dropEvidenceIndexes(t, db)

	lookups := map[string]string{
		"verification_evidence_criterion_time": `SELECT id FROM verification_evidence WHERE criterion_id = ? ORDER BY recorded_at DESC, id DESC`,
		"manual_evidence_criterion_time":       `SELECT id FROM manual_evidence WHERE criterion_id = ? ORDER BY recorded_at DESC, id DESC`,
	}
	for _, query := range lookups {
		if plan := queryPlan(t, db, query); !strings.Contains(plan, "SCAN") || !strings.Contains(plan, "TEMP B-TREE") {
			t.Fatalf("schema 9 plan was expected to scan and sort: %s", plan)
		}
	}
	before := readHistory(t, db, 7)

	// A read-only open of an old database reads the same history without upgrading it.
	readOnly, err := openReadOnlyDatabase(filepath.Dir(path), filepath.Base(path))
	if err != nil {
		t.Fatal(err)
	}
	defer readOnly.Close()
	if got := readHistory(t, readOnly, 7); !reflect.DeepEqual(got, before) {
		t.Fatal("a read-only schema 9 database returned another history")
	}

	// Readers leave pooled connections query-only, so upgrade through a fresh handle.
	writer, err := openDatabase(filepath.Dir(path), filepath.Base(path), false)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	err = databaseTransaction(ctx, writer, true, func(conn *sql.Conn) error {
		return migrate(ctx, conn, "demo")
	})
	if err != nil {
		t.Fatal(err)
	}
	writer.Close()
	db.Close()
	db, err = sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	var version int
	if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil || version != schemaVersion {
		t.Fatalf("version %d, err %v", version, err)
	}
	for index, query := range lookups {
		if plan := queryPlan(t, db, query); !strings.Contains(plan, "USING COVERING INDEX "+index) && !strings.Contains(plan, "USING INDEX "+index) ||
			strings.Contains(plan, "TEMP B-TREE") {
			t.Fatalf("schema %d plan does not use %s without sorting: %s", schemaVersion, index, plan)
		}
	}

	after := readHistory(t, db, 7)
	if !reflect.DeepEqual(after, before) {
		t.Fatal("the upgrade changed the evidence history")
	}
	for _, criterion := range after {
		if len(criterion.Evidence) == 0 || len(criterion.ManualEvidence) == 0 {
			t.Fatalf("criterion %d has no evidence", criterion.rowID)
		}
		for i := 1; i < len(criterion.Evidence); i++ {
			previous, current := criterion.Evidence[i-1], criterion.Evidence[i]
			if previous.Recorded < current.Recorded || previous.Recorded == current.Recorded && previous.ID < current.ID {
				t.Fatalf("automated evidence out of order: %+v before %+v", previous, current)
			}
		}
		for i := 1; i < len(criterion.ManualEvidence); i++ {
			previous, current := criterion.ManualEvidence[i-1], criterion.ManualEvidence[i]
			if previous.Recorded < current.Recorded || previous.Recorded == current.Recorded && previous.ID < current.ID {
				t.Fatalf("manual evidence out of order: %+v before %+v", previous, current)
			}
		}
	}
}

// TestBatchedHistory reads criteria across several query batches, including a criterion
// without evidence, and expects the same history as reading each criterion alone.
func TestBatchedHistory(t *testing.T) {
	ctx := context.Background()
	criteria := 2*historyBatch + 3
	db := historyDatabase(t, filepath.Join(t.TempDir(), "vt.db"), criteria, 3000, 1500)
	defer db.Close()
	if _, err := db.Exec(`INSERT INTO criterion(id,requirement_id,source_key,title,body,line) VALUES(?,1,'empty','t','b',0)`, criteria+1); err != nil {
		t.Fatal(err)
	}
	all := readHistory(t, db, criteria+1)
	if len(all[criteria].Evidence) != 0 || len(all[criteria].ManualEvidence) != 0 {
		t.Fatalf("a criterion without evidence received some: %+v", all[criteria])
	}
	err := databaseTransaction(ctx, db, false, func(conn *sql.Conn) error {
		for i := range all {
			alone := []CriterionDetails{{rowID: all[i].rowID}}
			if err := readCriterionHistory(ctx, conn, schemaVersion, alone); err != nil {
				return err
			}
			if !reflect.DeepEqual(alone[0], all[i]) {
				return fmt.Errorf("criterion %d differs when read in a batch", all[i].rowID)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// BenchmarkEvidenceHistory reads the history of 1,000 criteria with 20,000 automated
// and 20,000 manual records, with and without the schema 10 indexes. Reads are batched
// in both cases; before batching, the unindexed read took one scan and sort per criterion.
func BenchmarkEvidenceHistory(b *testing.B) {
	for _, indexed := range []bool{false, true} {
		b.Run(map[bool]string{false: "schema9", true: "indexed"}[indexed], func(b *testing.B) {
			db := historyDatabase(b, filepath.Join(b.TempDir(), "vt.db"), 1000, 20000, 20000)
			defer db.Close()
			if !indexed {
				dropEvidenceIndexes(b, db)
			}
			b.ResetTimer()
			for range b.N {
				readHistory(b, db, 1000)
			}
		})
	}
}
