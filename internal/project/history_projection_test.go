package project

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestRequirementHistoryProjection(t *testing.T) {
	ctx, dir := t.Context(), t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, ".veritrellis"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ConfigFile), nil, 0600); err != nil {
		t.Fatal(err)
	}
	db := historyDatabase(t, filepath.Join(dir, ".veritrellis", "state.db"), 3, 12, 6)
	defer db.Close()
	exec := func(query string) {
		t.Helper()
		if _, err := db.Exec(query); err != nil {
			t.Fatal(err)
		}
	}
	exec(`UPDATE requirement SET external_id=NULL, retired=1;
 UPDATE criterion SET external_id=NULL, retired=1 WHERE id=1;
 UPDATE criterion SET external_id='' WHERE id=2;
 UPDATE verification_evidence SET imported_from='ci',failure_kind='failure' WHERE result='FAILED';
 UPDATE manual_evidence SET imported_from='manual';
 INSERT INTO requirement(id,source,source_key,external_id,title,body,line) VALUES(2,'native','other','other','Other','',2);
 UPDATE criterion SET requirement_id=2 WHERE id=3;`)
	read := func() RequirementHistory {
		t.Helper()
		got, err := ReadVerificationHistory(ctx, dir, "local:1")
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	want := read()
	if len(want.Entries) != 12 {
		t.Fatalf("unscoped history: %+v", want)
	}
	for _, entry := range want.Entries {
		if entry.Criterion != "local:1" && entry.Criterion != "local:2" {
			t.Fatal(entry)
		}
		if entry.Kind == "manual" && (entry.Profile != "" || entry.Selector != "" || entry.FailureKind != "" || entry.ImportedFrom != "manual") {
			t.Fatal(entry)
		}
	}
	for _, change := range []struct{ table, update string }{
		{"verification_evidence", "scan_json='{'"}, {"verification_evidence", "mutation_json='{'"},
		{"verification_evidence", "duration_ms='bad'"}, {"verification_evidence", "exit_code='bad'"},
		{"verification_evidence", "evidence_uid=NULL"}, {"manual_evidence", "evidence_uid=NULL"},
	} {
		exec("CREATE TEMP TABLE saved AS SELECT * FROM " + change.table + "; UPDATE " + change.table + " SET " + change.update + " WHERE criterion_id=1")
		got, err := ReadVerificationHistory(ctx, dir, "local:1")
		if err == nil || len(got.Entries) != 0 {
			t.Fatalf("%v returned %+v, %v", change, got, err)
		}
		exec("DELETE FROM " + change.table + "; INSERT INTO " + change.table + " SELECT * FROM saved; DROP TABLE saved")
	}
	for version := schemaVersion - 1; version >= 10; version-- {
		exec(historyLayouts[version] + fmt.Sprintf(";PRAGMA user_version=%d", version))
		if got := read(); !reflect.DeepEqual(got, want) {
			t.Fatalf("schema %d differs: %+v", version, got)
		}
	}
}
