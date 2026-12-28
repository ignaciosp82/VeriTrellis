package project

import (
	"database/sql"
	"testing"
)

func TestHistoryMissingCase(t *testing.T) {
	selectors := []string{"t::a", "t::b"}
	xml := []reportFile{{name: "result.xml", data: []byte(`<testsuite><testcase classname="t" name="a"/></testsuite>`)}}
	pytest := []byte(`{"exit_code":0,"cases":{"t::a":{"matched":1,"phases":{"setup":"passed","call":"passed","teardown":"passed"}},"t::b":{"matched":0}}}`)
	for format, cases := range map[string]map[string]caseResult{
		"Go":     settleGoCases(map[string]string{"t::a": "PASSED", "t::b": ""}, nil, "PASSED"),
		"JUnit":  junitGroupOutcomes(xml, selectors, 0),
		"pytest": pytestGroupOutcomes(pytest, selectors, 0),
	} {
		if !cases["t::b"].missing || cases["t::b"].Outcome != "ERROR" || cases["t::a"].missing || cases["t::a"].Outcome != "PASSED" {
			t.Errorf("%s lost distinction between an observed pass and missing result: %+v", format, cases)
		}
	}
}

func TestHistoryLocalIsolation(t *testing.T) {
	id := func(p sqliteHistory) string {
		db, err := openReadOnlyDatabase(p.root, p.database)
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		var uid string
		if err := db.QueryRow("SELECT uid FROM history_local_project WHERE id=1").Scan(&uid); err != nil {
			t.Fatal(err)
		}
		return uid
	}
	p := newSQLiteHistory(t)
	if first := id(p); len(first) <= 128 || id(p) != first || id(newSQLiteHistory(t)) == first {
		t.Fatal("unstable or shared local identity")
	}
}

func TestHistoryUnobservedTimeout(t *testing.T) {
	p := newSQLiteHistory(t)
	h := mixedHistory(t)
	r := h.Runs["run"]
	h.Processes = nil
	h.Results = nil
	h.Evidence = nil
	c := historyCapture{definitions: h, invocation: historyInvocation{h.ProjectID, "run", r}, checks: map[string]historyCheck{"one": r.Selection[0], "two": r.Selection[1]}}
	plans := []VerificationPlan{{Approval: "one", group: &checkGroup{}}, {Approval: "two", group: &checkGroup{}}}
	db, err := openDatabase(p.root, p.database, false)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := t.Context()
	err = databaseTransaction(ctx, db, true, func(conn *sql.Conn) error {
		return c.store(ctx, conn, plans, VerificationResult{Outcome: "TIMEOUT"}, nil, []capturedEvidence{{uid: "a"}, {uid: "b"}})
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := p.readRun(ctx, historyKey{h.ProjectID, "run"})
	if err != nil || len(got.Results) != 0 || len(got.Evidence) != 0 || len(got.Processes) != 1 {
		t.Fatalf("unreported cases: %+v %v", got, err)
	}
}
