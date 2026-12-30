package project

import (
	"database/sql"
	"fmt"
	"testing"
)

func TestCompactLinkIntegrity(t *testing.T) {
	p := newSQLiteHistory(t)
	db, err := openDatabase(p.root, p.database, false)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := t.Context()
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := db.ExecContext(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	// The first row names the process but its case timed out. Every
	// subsequent check shares the second row's observed result.
	const last = historyBatchRows + 2
	exec(`
 INSERT INTO requirement(id,source,source_key,title,body,line) VALUES(1,'spec','req','title','body',1);
 INSERT INTO criterion(id,requirement_id,source_key,title,body,line) VALUES(1,1,'case','title','body',2);
 INSERT INTO history_run VALUES('project','run','scope',x'7b7d',zeroblob(32),zeroblob(32),0,2);
 WITH RECURSIVE seq(n) AS (SELECT 1 UNION ALL SELECT n+1 FROM seq WHERE n<?)
 INSERT INTO verification_evidence(id,criterion_id,revision,selector,profile,plan_hash,environment_hash,command_json,result,duration_ms,evidence_uid)
 SELECT n,1,'revision',CASE n WHEN 1 THEN 'unobserved' ELSE 'case' END,'local','plan','env','[]',
 CASE n WHEN 1 THEN 'TIMEOUT' ELSE 'PASSED' END,10,printf('%032x',n) FROM seq`, last)
	key := historyKey{"project", "run"}
	uid := func(n int) string { return fmt.Sprintf("%032x", n) }
	h := historyModel{
		CurrentScope: "scope", Scopes: map[string]historyScope{"scope": {Revision: "revision"}},
		Processes: map[string]historyProcess{uid(1): {RunID: key.Run}},
		Results:   map[string]caseObservation{uid(2): {ProcessID: uid(1), CaseID: "case", Outcome: "PASSED"}},
		Evidence:  make(map[string]evidenceLink),
	}
	cv := h.Criteria.retain(key.Project, criterionVersion{RequirementID: "local:1", CriterionID: "local:1"})
	pv := h.Profiles.retain(key.Project, historyProfile{Name: "local"})
	mv := h.Mappings.retain(key.Project, historyMapping{CriterionVersion: cv, ProfileVersion: pv, CaseID: "case"})
	contextID := h.Contexts.retain(key.Project, historyContext{Approval: "plan"})
	var links []compactLink
	for i := 2; i <= last; i++ {
		h.Evidence[uid(i)] = evidenceLink{ResultID: uid(2), CriterionVersion: cv, MappingVersion: mv, ContextVersion: contextID}
		links = append(links, compactLink{int64(i), 2})
	}
	store := func() error {
		return databaseTransaction(ctx, db, true, func(conn *sql.Conn) error {
			return storeCompactLinks(ctx, conn, key, 1, links)
		})
	}
	reader, err := openReadOnlyDatabase(p.root, p.database)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	validate := func() error {
		return databaseTransaction(ctx, reader, false, func(conn *sql.Conn) error {
			return validateCompactLinks(ctx, conn, key, h, nil)
		})
	}
	for _, trigger := range []string{"history_compact_group", fmt.Sprintf("history_compact_link WHEN NEW.id=%d", last)} {
		exec("CREATE TRIGGER skip_link BEFORE INSERT ON " + trigger + " BEGIN SELECT RAISE(IGNORE); END")
		if err := store(); err == nil {
			t.Fatalf("silently omitted %s", trigger)
		}
		var n int
		if err := db.QueryRow("SELECT (SELECT count(*) FROM history_compact_group)+(SELECT count(*) FROM history_compact_link)").Scan(&n); err != nil || n != 0 {
			t.Fatalf("incomplete rollback: %d rows, %v", n, err)
		}
		exec("DROP TRIGGER skip_link")
	}
	if err := store(); err != nil {
		t.Fatal(err)
	}
	if err := validate(); err != nil {
		t.Fatal(err)
	}
	// Titles, file moves and retirement do not retroactively change local identities.
	exec("UPDATE requirement SET source='moved', title='Renamed', retired=1")
	exec("UPDATE criterion SET title='Updated', retired=1")
	if err := validate(); err != nil {
		t.Fatalf("rejected historical identity after a move: %v", err)
	}
	var count int
	if err := db.QueryRow(`SELECT count(*) FROM history_automated WHERE
 (id=1 AND history_project IS NULL AND history_run IS NULL AND history_process IS NULL AND history_result IS NULL)
 OR (id>1 AND history_project='project' AND history_run='run' AND history_process=? AND history_result=?)`,
		uid(1), uid(2)).Scan(&count); err != nil || count != last {
		t.Fatalf("incorrect projected links: %d %v", count, err)
	}
	for _, damage := range []string{"result='FAILED'", "selector='else'", "revision='another'"} {
		exec("UPDATE verification_evidence SET " + damage + " WHERE id=3")
		if validate() == nil {
			t.Fatalf("accepted modified evidence: %s", damage)
		}
		exec("UPDATE verification_evidence SET result='PASSED',selector='case',revision='revision' WHERE id=3")
	}
	exec("UPDATE history_compact_link SET result=3 WHERE id=2")
	if validate() == nil {
		t.Fatal("accepted incorrect result attribution")
	}
	exec("DELETE FROM history_compact_link WHERE id=2")
	if validate() == nil {
		t.Fatal("accepted missing result link")
	}
	exec("DELETE FROM history_compact_link")
	h.Results, h.Evidence = nil, nil
	if err := validate(); err != nil {
		t.Fatalf("unobserved process: %v", err)
	}
	exec("DELETE FROM history_compact_group")
	if validate() == nil {
		t.Fatal("accepted missing process")
	}
}
