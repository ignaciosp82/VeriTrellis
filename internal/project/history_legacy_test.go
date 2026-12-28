package project

import (
	"bytes"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestLegacyHistoryFidelity(t *testing.T) {
	ctx, dir := t.Context(), t.TempDir()
	upgrade := func() error { return initializeDatabase(ctx, dir, "copy.db", "demo") }
	if err := upgrade(); err != nil {
		t.Fatal(err)
	}
	db, err := openDatabase(dir, "copy.db", false)
	if err != nil {
		t.Fatal(err)
	}
	// A shared timestamp and duration do not imply a shared process.
	_, err = db.Exec(dropHistorySchema + `
 PRAGMA user_version=12;
 INSERT INTO requirement(id,source,source_key,title,body,line) VALUES(5,'spec','req','Order','body',1);
 INSERT INTO criterion(id,requirement_id,source_key,title,body,line) VALUES(17,5,'case','Pay','details',2);
 INSERT INTO verification_evidence(id,criterion_id,revision,selector,profile,plan_hash,environment_hash,command_json,
 result,exit_code,duration_ms,recorded_at,evidence_type,evidence_origin,evidence_uid,context_portable,context_strict,
 imported_from,failure_kind,scan_json,mutation_json) VALUES
 (31,17,'abc','checkout','security','plan1','env1','["scan"]','PASSED',0,12,'2026-01-01T00:00:00.123Z',
 'scan','local','11111111111111111111111111111111','portable','strict','','',
 '{"scanner":"osv-scanner", "packages":3, "minimum_severity":"high", "findings":[]}',''),
 (47,17,'abc','checkout','mutants','plan2','env2','["mutate"]','FAILED',1,12,'2026-01-01T00:00:00.123Z',
 'mutation','ci','22222222222222222222222222222222','portable2','strict2','build-12','failure','',
 '{"killed":2, "survived":3, "minimum_score":80, "mutants":[]}');
 INSERT INTO manual_evidence(id,criterion_id,revision,context_hash,author,description,result,recorded_at,evidence_uid,imported_from)
 VALUES(31,17,'def','context','Alice','Reviewed checkout','FAILED','2026-01-02T00:02:00.456Z','33333333333333333333333333333333','review-bundle');`)
	db.Close()
	if err != nil {
		t.Fatal(err)
	}
	snapshot := func() []byte {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(dir, "copy.db"))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	before := snapshot()
	legacy, err := readRequirementHistory(ctx, dir, "copy.db", "local:5", true)
	if err != nil || len(legacy.Criteria) != 1 || len(legacy.Criteria[0].Evidence) != 2 || len(legacy.Criteria[0].ManualEvidence) != 1 {
		t.Fatalf("read v12 history: %+v, %v", legacy, err)
	}
	if !bytes.Equal(before, snapshot()) {
		t.Fatal("reading legacy evidence changed the database")
	}

	// Force a conflict late in v14 after the v13 migration has run.
	db, err = openDatabase(dir, "copy.db", false)
	if err != nil {
		t.Fatal(err)
	}
	err = databaseTransaction(ctx, db, true, func(conn *sql.Conn) error {
		if _, err := conn.ExecContext(ctx, "CREATE TABLE history_manual (conflict TEXT)"); err != nil {
			return err
		}
		return migrate(ctx, conn, "demo")
	})
	db.Close()
	if err == nil || !strings.Contains(err.Error(), "history_manual already exists") || !bytes.Equal(before, snapshot()) {
		t.Fatalf("expected complete rollback of view conflict: %v", err)
	}
	checkHistoryIntegrity(t, dir, 12)
	if err := upgrade(); err != nil {
		t.Fatal(err)
	}
	checkHistoryIntegrity(t, dir, schemaVersion)
	got, err := readRequirementHistory(ctx, dir, "copy.db", "local:5", true)
	if err != nil || !reflect.DeepEqual(got, legacy) {
		t.Fatalf("history changed after retry: got %+v, want %+v, error %v", got, legacy, err)
	}

	// Compare raw columns too, including JSON whitespace and command details.
	original := filepath.Join(dir, "original.db")
	if err := os.WriteFile(original, before, 0600); err != nil {
		t.Fatal(err)
	}
	db, err = openReadOnlyDatabase(dir, "copy.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, "ATTACH DATABASE ? AS original", filepath.ToSlash(original)); err != nil {
		t.Fatal(err)
	}
	for table, view := range map[string]string{"verification_evidence": "history_automated", "manual_evidence": "history_manual"} {
		for _, target := range []string{table, view} {
			columns := "*"
			if target == view {
				columns += ", NULL AS history_project, NULL AS history_run, NULL AS history_process, NULL AS history_result"
			}
			// Original IDs are unique, so inclusion and equal counts exclude duplicates.
			query := fmt.Sprintf(`
 SELECT (SELECT count(*) FROM original.%[1]s) = (SELECT count(*) FROM main.%[2]s)
 AND NOT EXISTS (
   SELECT %[3]s FROM original.%[1]s
   EXCEPT SELECT * FROM main.%[2]s
 )`, table, target, columns)
			var equal bool
			if err := conn.QueryRowContext(ctx, query).Scan(&equal); err != nil || !equal {
				t.Fatalf("%s differs from original %s: %v", target, table, err)
			}
		}
	}
}
