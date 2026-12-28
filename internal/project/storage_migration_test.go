package project

import (
	"bytes"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const dropCompact = "DROP VIEW history_manual; DROP VIEW history_automated; DROP TABLE history_compact_link; DROP TABLE history_compact_group;" + historyViewsDDL
const dropLinks = dropCompact + dropOldLinks
const dropOldLinks = "DROP VIEW history_manual; DROP VIEW history_automated; DROP TABLE history_evidence_link; DROP INDEX history_evidence_lookup;"
const dropNormalized = historyDropDDL + " DROP TABLE history_local_project;"
const dropHistorySchema = dropLinks + dropNormalized

// Undo the additive migrations in storage.go on a disposable v16 fixture.
// Each key names the layout left after removing the following version.
var historyLayouts = map[int]string{
	15: dropCompact,
	14: "", // v15 adds a codec, not tables
	13: dropOldLinks,
	12: dropNormalized,
	11: "DROP TABLE agent_request",
	10: "ALTER TABLE verification_evidence DROP COLUMN mutation_json",
	9:  "DROP INDEX verification_evidence_criterion_time; DROP INDEX manual_evidence_criterion_time",
	8:  "ALTER TABLE verification_evidence DROP COLUMN scan_json",
	7:  "ALTER TABLE verification_evidence DROP COLUMN failure_kind",
	6: `DROP INDEX verification_evidence_uid;
 DROP INDEX manual_evidence_uid;
 ALTER TABLE verification_evidence DROP COLUMN evidence_uid;
 ALTER TABLE verification_evidence DROP COLUMN context_portable;
 ALTER TABLE verification_evidence DROP COLUMN context_strict;
 ALTER TABLE verification_evidence DROP COLUMN imported_from;
 ALTER TABLE manual_evidence DROP COLUMN evidence_uid;
 ALTER TABLE manual_evidence DROP COLUMN imported_from`,
	5: `DROP TABLE import_membership;
 ALTER TABLE criterion DROP COLUMN retired;
 ALTER TABLE requirement DROP COLUMN retired`,
	4: `ALTER TABLE verification_evidence DROP COLUMN evidence_origin;
 ALTER TABLE verification_evidence DROP COLUMN evidence_type`,
	3: "DROP TABLE manual_evidence",
	2: "DROP TABLE verification_evidence",
	1: "DROP TABLE criterion; DROP TABLE requirement",
}

func TestSQLiteHistoryMigration(t *testing.T) {
	ctx := t.Context()
	root := t.TempDir()
	if err := initializeDatabase(ctx, root, "seed.db", "demo"); err != nil {
		t.Fatal(err)
	}
	seed, err := openDatabase(root, "seed.db", false)
	if err != nil {
		t.Fatal(err)
	}
	defer seed.Close()
	if _, err := seed.Exec(`
 INSERT INTO requirement(id,source,source_key,title,body,line) VALUES(5,'spec','req','Order','body',1);
 INSERT INTO criterion(id,requirement_id,source_key,title,body,line) VALUES(17,5,'case','Pay','details',2);
 INSERT INTO verification_evidence(id,criterion_id,revision,selector,profile,plan_hash,environment_hash,command_json,result,exit_code,duration_ms,recorded_at,evidence_type,evidence_origin,evidence_uid,context_portable,context_strict,imported_from)
 VALUES (31,17,'abc','checkout','local','plan','env','["test"]','FAILED',1,12,'2026-01-01T00:00:00Z','test','local','11111111111111111111111111111111','portable','strict','bundle'),
 (47,17,'abc','checkout','local','plan','env','["test"]','PASSED',0,20,'2026-01-01T00:01:00Z','test','local','22222222222222222222222222222222','portable','strict','bundle');
 INSERT INTO manual_evidence(id,criterion_id,revision,context_hash,author,description,result,recorded_at,evidence_uid,imported_from)
 VALUES(62,17,'abc','context','Alice','review','PASSED','2026-01-01T00:02:00Z','33333333333333333333333333333333','review-bundle')`); err != nil {
		t.Fatal(err)
	}

	for version := schemaVersion + 1; version >= 1; version-- {
		if version < schemaVersion {
			ddl, ok := historyLayouts[version]
			if !ok {
				t.Fatalf("add a fixture for schema %d", version)
			}
			if _, err := seed.Exec(ddl); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := seed.Exec(fmt.Sprintf("PRAGMA user_version = %d", version)); err != nil {
			t.Fatal(err)
		}
		t.Run(fmt.Sprintf("v%d", version), func(t *testing.T) {
			dir := t.TempDir()
			file := filepath.Join(dir, "copy.db")
			if _, err := seed.Exec("VACUUM INTO ?", filepath.ToSlash(file)); err != nil {
				t.Fatal(err)
			}
			snapshot := func() []byte {
				t.Helper()
				data, err := os.ReadFile(file)
				if err != nil {
					t.Fatal(err)
				}
				return data
			}
			before := snapshot()
			upgrade := func() error { return initializeDatabase(ctx, dir, "copy.db", "demo") }
			if version > schemaVersion {
				if err := upgrade(); err == nil || !strings.Contains(err.Error(), "unsupported schema version") || !bytes.Equal(before, snapshot()) {
					t.Fatalf("future schema changed or accepted: %v", err)
				}
				checkHistoryIntegrity(t, dir, version)
				return
			}
			if version < 13 || version == 15 {
				// Collide after earlier DDL has executed inside the same transaction.
				conflict := "history_fact"
				if version == 15 {
					conflict = "history_compact_link"
				}
				db, err := openDatabase(dir, "copy.db", false)
				if err != nil {
					t.Fatal(err)
				}
				err = databaseTransaction(ctx, db, true, func(conn *sql.Conn) error {
					if _, err := conn.ExecContext(ctx, "CREATE TABLE "+conflict+" (conflict TEXT)"); err != nil {
						return err
					}
					return migrate(ctx, conn, "demo")
				})
				db.Close()
				if err == nil || !strings.Contains(err.Error(), conflict+" already exists") {
					t.Fatalf("expected a late migration failure, got %v", err)
				}
				if !bytes.Equal(before, snapshot()) {
					t.Fatal("failed migration changed the database")
				}
				checkHistoryIntegrity(t, dir, version)
			}
			if err := upgrade(); err != nil {
				t.Fatal(err)
			}
			checkHistoryIntegrity(t, dir, schemaVersion)
			checkMigratedHistory(t, dir, version)
			first := snapshot()
			if err := upgrade(); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(first, snapshot()) {
				t.Fatal("second migration changed the database")
			}
			checkHistoryIntegrity(t, dir, schemaVersion)
		})
	}
}

func checkHistoryIntegrity(t *testing.T, dir string, version int) {
	t.Helper()
	db, err := openReadOnlyDatabase(dir, "copy.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var got int
	var result string
	if err := db.QueryRow("PRAGMA user_version").Scan(&got); err != nil || got != version {
		t.Fatalf("schema %d, want %d: %v", got, version, err)
	}
	if err := db.QueryRow("PRAGMA integrity_check").Scan(&result); err != nil || result != "ok" {
		t.Fatalf("integrity: %s %v", result, err)
	}
	if err := db.QueryRow("SELECT count(*) FROM pragma_foreign_key_check").Scan(&got); err != nil || got != 0 {
		t.Fatalf("foreign key violations: %d %v", got, err)
	}
}

func checkMigratedHistory(t *testing.T, dir string, version int) {
	t.Helper()
	db, err := openReadOnlyDatabase(dir, "copy.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	count := func(query string, want int) {
		t.Helper()
		var got int
		if err := db.QueryRow("SELECT count(*) FROM " + query).Scan(&got); err != nil || got != want {
			t.Fatalf("%s: got %d, want %d: %v", query, got, want, err)
		}
	}
	automated, manual := 0, 0
	if version >= 2 {
		count("criterion WHERE id=17 AND requirement_id=5", 1)
	}
	if version >= 3 {
		automated = 2
		count(`verification_evidence WHERE criterion_id=17 AND revision='abc' AND selector='checkout' AND profile='local' AND plan_hash='plan' AND environment_hash='env'
 AND length(evidence_uid)=32 AND ((id=31 AND result='FAILED' AND recorded_at='2026-01-01T00:00:00Z') OR (id=47 AND result='PASSED' AND recorded_at='2026-01-01T00:01:00Z'))`, 2)
		if version < 5 {
			count("verification_evidence WHERE evidence_type='unclassified' AND evidence_origin='unknown'", 2)
		} else {
			count("verification_evidence WHERE evidence_type='test' AND evidence_origin='local'", 2)
		}
	}
	if version >= 4 {
		manual = 1
		count("manual_evidence WHERE id=62 AND criterion_id=17 AND revision='abc' AND context_hash='context' AND author='Alice' AND description='review' AND result='PASSED' AND recorded_at='2026-01-01T00:02:00Z' AND length(evidence_uid)=32", 1)
	}
	count("verification_evidence", automated)
	count("manual_evidence", manual)
	if version >= 7 {
		count(`verification_evidence WHERE imported_from='bundle' AND context_portable='portable' AND context_strict='strict'
 AND ((id=31 AND evidence_uid='11111111111111111111111111111111') OR (id=47 AND evidence_uid='22222222222222222222222222222222'))`, 2)
		count("manual_evidence WHERE imported_from='review-bundle' AND evidence_uid='33333333333333333333333333333333'", 1)
	} else {
		count("verification_evidence WHERE imported_from='' AND context_portable='' AND context_strict=''", automated)
		count("manual_evidence WHERE imported_from=''", manual)
	}
}
