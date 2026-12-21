package project

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// flakyDatabase records attempts groups of attempts per criterion on one revision
// and context. Outcomes follow mode: "consistent" passes every attempt, "mixed"
// fails every fourth attempt of every tenth criterion and "errors" turns every
// fifth attempt into an execution error.
func flakyDatabase(tb testing.TB, path string, criteria, attempts int, mode string) *sql.DB {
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
	for c := 1; c <= criteria; c++ {
		statements = append(statements, fmt.Sprintf(
			`INSERT INTO criterion(id,requirement_id,source_key,external_id,title,body,line) VALUES(%d,1,'AC-%d','AC-%d','t','b',%d)`, c, c, c, c))
		for a := 0; a < attempts; a++ {
			result := "PASSED"
			switch {
			case mode == "mixed" && c%10 == 0 && a%4 == 3:
				result = "FAILED"
			case mode == "errors" && a%5 == 4:
				result = "ERROR"
			}
			statements = append(statements, fmt.Sprintf(`INSERT INTO verification_evidence
				(criterion_id,revision,selector,profile,plan_hash,environment_hash,command_json,result,duration_ms,recorded_at,evidence_uid)
				VALUES(%d,'rev','check','default','plan','env','[]','%s',1,'2026-12-01T00:%02d:%02d.%03dZ','%d-%d')`,
				c, result, a/60%60, a%60, c%1000, c, a))
		}
	}
	statements = append(statements, "COMMIT")
	if _, err := conn.ExecContext(ctx, strings.Join(statements, ";\n")); err != nil {
		tb.Fatal(err)
	}
	return db
}

func qualityOf(tb testing.TB, db *sql.DB, all bool) TestQuality {
	tb.Helper()
	ctx := context.Background()
	var quality TestQuality
	err := databaseTransaction(ctx, db, false, func(conn *sql.Conn) error {
		version, err := databaseVersion(ctx, conn, false)
		if err != nil {
			return err
		}
		quality, err = evaluateTestQuality(ctx, conn, version, DefaultMinimumAttempts, all)
		return err
	})
	if err != nil {
		tb.Fatal(err)
	}
	return quality
}

// BenchmarkTestQuality reads 100,000 attempts in groups of ten, as issue #98 measured.
func BenchmarkTestQuality(b *testing.B) {
	for _, mode := range []string{"consistent", "mixed", "errors"} {
		b.Run(mode, func(b *testing.B) {
			db := flakyDatabase(b, filepath.Join(b.TempDir(), "vt.db"), 10000, 10, mode)
			defer db.Close()
			for _, all := range []bool{false, true} {
				b.Run(map[bool]string{false: "listed", true: "all"}[all], func(b *testing.B) {
					for range b.N {
						qualityOf(b, db, all)
					}
				})
			}
		})
	}
}

// TestTestQualityListedAttempts compares the default listing, which counts in SQL and
// reads attempts only for listed groups, with the single ordered pass behind --all on
// varied evidence: several requirements, revisions and contexts, imported records
// with and without a strict context, interleaved and equal timestamps, every result
// and a retired criterion.
func TestTestQualityListedAttempts(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "vt.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := migrate(ctx, conn, "demo"); err != nil {
		t.Fatal(err)
	}
	statements := []string{
		`INSERT INTO requirement(id,source,source_key,external_id,title,body,line) VALUES(1,'b.md','R1','REQ-B','t','b',5),(2,'a.md','R2','REQ-A','t','b',9),(3,'a.md','R3',NULL,'t','b',2)`,
		`INSERT INTO criterion(id,requirement_id,source_key,external_id,title,body,line,retired) VALUES
			(1,1,'C1','AC-1','t','b',1,0),(2,1,'C2','AC-2','t','b',0,0),(3,2,'C3','AC-3','t','b',1,0),(4,3,'C4',NULL,'t','b',1,0),(5,2,'C5','AC-5','t','b',2,1)`,
	}
	results := []string{"PASSED", "FAILED", "PASSED", "TIMEOUT", "PASSED", "ERROR", "SKIPPED", "PASSED", "FAILED", "PASSED", "PASSED"}
	id := 0
	for criterion := 1; criterion <= 5; criterion++ {
		for revision := range 2 {
			for attempt := range 40 {
				id++
				plan := fmt.Sprintf("plan-%d", (attempt+criterion)%3)
				imported, strict := "", ""
				if attempt%5 == 4 {
					imported, strict = "signer:abc", []string{"", "linux/amd64:exe"}[attempt%2]
				}
				result := results[(attempt+criterion+revision)%len(results)]
				if criterion == 4 || criterion == 2 && revision == 1 {
					result = "PASSED" // consistent groups stay out of the default listing
				}
				// Timestamps go backwards for some rows and repeat for others.
				stamp := fmt.Sprintf("2026-12-0%dT10:%02d:00.000Z", 1+revision, (attempt*7+criterion)%11)
				statements = append(statements, fmt.Sprintf(`INSERT INTO verification_evidence
					(id,criterion_id,revision,selector,profile,plan_hash,environment_hash,command_json,result,duration_ms,recorded_at,evidence_uid,imported_from,context_strict,failure_kind)
					VALUES(%d,%d,'rev-%d','sel-%d','prof-%d','%s','env','[]','%s',1,'%s','u%d','%s','%s','%s')`,
					1000-id, criterion, revision, attempt%2, criterion%2, plan, result, stamp, id, imported, strict,
					map[bool]string{true: "error", false: ""}[result == "FAILED" && attempt%2 == 0]))
			}
		}
	}
	if _, err := conn.ExecContext(ctx, strings.Join(statements, ";\n")); err != nil {
		t.Fatal(err)
	}
	conn.Close()
	for _, minimum := range []int{2, 3, 5} {
		var listed, all TestQuality
		err := databaseTransaction(ctx, db, false, func(conn *sql.Conn) error {
			var err error
			if listed, err = evaluateTestQuality(ctx, conn, schemaVersion, minimum, false); err != nil {
				return err
			}
			all, err = evaluateTestQuality(ctx, conn, schemaVersion, minimum, true)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		want := TestQuality{MinimumAttempts: minimum, Counts: all.Counts, Checks: []QualityCheck{}}
		for _, check := range all.Checks {
			if check.listed() {
				want.Checks = append(want.Checks, check)
			}
		}
		if len(all.Checks) < 20 || len(want.Checks) < 5 || len(want.Checks) == len(all.Checks) || want.Counts[QualityFlaky] == 0 {
			t.Fatalf("the fixture does not exercise listing: %d groups, %d listed, %v", len(all.Checks), len(want.Checks), want.Counts)
		}
		if !reflect.DeepEqual(listed, want) {
			got, _ := json.MarshalIndent(listed, "", " ")
			expected, _ := json.MarshalIndent(want, "", " ")
			t.Fatalf("minimum %d: listed groups differ from the single pass\ngot %s\nwant %s", minimum, got, expected)
		}
	}
}
