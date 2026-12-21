package project

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// releaseHistory records one automated and one manual record per criterion at the
// base and the target, and unrelated records at other revisions.
func releaseHistory(tb testing.TB, criteria, unrelated int) *sql.DB {
	tb.Helper()
	ctx := context.Background()
	db, err := sql.Open("sqlite", filepath.Join(tb.TempDir(), "vt.db"))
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
	insert := func(criterion int, revision string, i int) {
		statements = append(statements, fmt.Sprintf(`INSERT INTO verification_evidence
			(criterion_id,revision,selector,profile,plan_hash,environment_hash,command_json,result,duration_ms,recorded_at,evidence_uid)
			VALUES(%d,'%s','check','default','plan','env','[]','PASSED',1,'2026-12-01T00:00:%02d.%03dZ','a%d')`, criterion, revision, i%60, i%1000, i),
			fmt.Sprintf(`INSERT INTO manual_evidence(criterion_id,revision,context_hash,author,description,result,recorded_at,evidence_uid)
			VALUES(%d,'%s','ctx','qa','review','PASSED','2026-12-01T00:00:%02d.%03dZ','m%d')`, criterion, revision, i%60, i%1000, i))
	}
	n := 0
	for c := 1; c <= criteria; c++ {
		statements = append(statements, fmt.Sprintf(
			`INSERT INTO criterion(id,requirement_id,source_key,external_id,title,body,line) VALUES(%d,1,'AC-%d','AC-%d','t','b',%d)`, c, c, c, c))
		for _, revision := range []string{"base", "target"} {
			n++
			insert(c, revision, n)
		}
	}
	for i := range unrelated {
		n++
		insert(1+i%criteria, fmt.Sprintf("old-%d", i/criteria), n)
	}
	statements = append(statements, "COMMIT")
	if _, err := conn.ExecContext(ctx, strings.Join(statements, ";\n")); err != nil {
		tb.Fatal(err)
	}
	return db
}

func readReleaseHistory(tb testing.TB, db *sql.DB, criteria int, revisions ...string) (rows int) {
	tb.Helper()
	ctx := context.Background()
	items := make([]CriterionDetails, criteria)
	pointers := make([]*CriterionDetails, criteria)
	for i := range items {
		items[i].rowID = int64(i + 1)
		pointers[i] = &items[i]
	}
	err := databaseTransaction(ctx, db, false, func(conn *sql.Conn) error {
		return readHistories(ctx, conn, schemaVersion, pointers, revisions...)
	})
	if err != nil {
		tb.Fatal(err)
	}
	for _, item := range items {
		rows += len(item.Evidence) + len(item.ManualEvidence)
	}
	return rows
}

// TestReleaseHistoryReads reads only the base and target records, newest first, as
// the full history lists them.
func TestReleaseHistoryReads(t *testing.T) {
	db := releaseHistory(t, 20, 400)
	defer db.Close()
	if rows := readReleaseHistory(t, db, 20, "base", "target"); rows != 80 {
		t.Fatalf("read %d records, want 80", rows)
	}
	if rows := readReleaseHistory(t, db, 20); rows != 880 {
		t.Fatalf("read %d records without a filter, want 880", rows)
	}
}

// BenchmarkReleaseHistory reads 1,000 criteria with a fixed base and target and a
// growing unrelated history, with and without the revision filter.
func BenchmarkReleaseHistory(b *testing.B) {
	for _, unrelated := range []int{0, 20000, 100000} {
		db := releaseHistory(b, 1000, unrelated)
		for _, filtered := range []bool{false, true} {
			b.Run(fmt.Sprintf("unrelated=%d/filtered=%v", unrelated, filtered), func(b *testing.B) {
				var revisions []string
				if filtered {
					revisions = []string{"base", "target"}
				}
				var rows int
				for range b.N {
					rows = readReleaseHistory(b, db, 1000, revisions...)
				}
				b.ReportMetric(float64(rows), "rows")
			})
		}
		db.Close()
	}
}
