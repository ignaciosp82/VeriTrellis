package project

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func mutationPlan(selector string, minimum int) VerificationPlan {
	return VerificationPlan{Root: "/project", Selector: selector, MinimumScore: minimum, ResultFormat: mutationFormat}
}

func judgeMutation(report string, plan VerificationPlan, exit int) (string, *MutationSummary) {
	return mutationOutcome([]reportFile{{"mutation.json", []byte(report)}}, nil, plan, "", &exit)
}

func mutantJSON(id int, status string) string {
	return fmt.Sprintf(`{"id":"%d","mutatorName":"M","status":%q,"location":{"start":{"line":%d,"column":2},"end":{"line":%d,"column":3}}}`, id, status, id, id)
}

func mutationJSON(statuses ...string) string {
	mutants := make([]string, len(statuses))
	for i, status := range statuses {
		mutants[i] = mutantJSON(i+1, status)
	}
	return `{"schemaVersion":"2","thresholds":{"high":80,"low":60},"files":{"src/a.js":{"language":"javascript","source":"","mutants":[` + strings.Join(mutants, ",") + `]}}}`
}

// TestMutationOutcomes judges reports written by StrykerJS 10.2.0 and small
// reports for the statuses that those runs did not produce.
func TestMutationOutcomes(t *testing.T) {
	fixture := func(name string) string {
		data, err := os.ReadFile(filepath.Join("..", "..", "examples", "mutation-report", "fixtures", name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	outcome, strong := judgeMutation(fixture("stryker-strong.json"), mutationPlan("discount.mjs", 80), 0)
	if outcome != "PASSED" || strong.Killed != 6 || strong.Survived != 1 || *strong.Score != 85.71 || strong.Tool != "StrykerJS" || strong.ToolVersion != "10.2.0" ||
		!reflect.DeepEqual(strong.Mutants, []Mutant{{ID: strong.Mutants[0].ID, Status: "Survived", File: "discount.mjs", Line: 2, Column: 7,
			Mutator: "EqualityOperator", Replacement: "discount <= 0", Tests: []string{"discount.test.mjs"}, TestCount: 1}}) {
		t.Fatalf("strong suite: %s %+v", outcome, strong)
	}
	outcome, weak := judgeMutation(fixture("stryker-weak.json"), mutationPlan("discount.mjs", 80), 0)
	if outcome != "FAILED" || weak.Killed != 3 || weak.Survived != 3 || weak.NoCoverage != 1 || *weak.Score != 50 || len(weak.Mutants) != 4 || weak.Mutants[3].Status != "NoCoverage" {
		t.Fatalf("weak suite: %s %+v", outcome, weak)
	}
	// Stryker's own break threshold exits with an error for a score below it.
	if outcome, _ := judgeMutation(fixture("stryker-weak.json"), mutationPlan("discount.mjs", 80), 1); outcome != "FAILED" {
		t.Fatalf("a low score with a nonzero exit: %s", outcome)
	}
	for _, tt := range []struct {
		name     string
		statuses []string
		minimum  int
		exit     int
		want     string
		score    float64
		reason   string
	}{
		{"exact minimum", []string{"Killed", "Killed", "Killed", "Survived"}, 75, 0, "PASSED", 75, ""},
		{"rounded score below the minimum", append(slices.Repeat([]string{"Killed"}, 2), "Survived"), 67, 0, "FAILED", 66.66, ""},
		{"unscored statuses", []string{"Killed", "Timeout", "CompileError", "Ignored", "NoCoverage"}, 100, 0, "PASSED", 100, ""},
		{"pending mutants", []string{"Killed", "Pending"}, 50, 0, "ERROR", 100, "incomplete run: 1 pending and 0 with runtime errors"},
		{"runtime errors", []string{"Killed", "RuntimeError"}, 50, 0, "ERROR", 100, "incomplete run: 0 pending and 1 with runtime errors"},
		{"empty denominator", []string{"NoCoverage", "Timeout"}, 1, 0, "ERROR", -1, "unknown score: no mutant was killed or survived"},
		{"exit disagrees", []string{"Killed"}, 50, 1, "ERROR", 100, "the report meets the minimum score but the command exited 1"},
	} {
		outcome, s := judgeMutation(mutationJSON(tt.statuses...), mutationPlan("src", tt.minimum), tt.exit)
		if outcome != tt.want || s.Error != tt.reason || (s.Score == nil) != (tt.score < 0) || s.Score != nil && *s.Score != tt.score {
			t.Errorf("%s: %s %+v", tt.name, outcome, s)
		}
		total := s.Killed + s.Survived + s.NoCoverage + s.Timeout + s.RuntimeError + s.CompileError + s.Ignored + s.Pending
		if total != len(tt.statuses) {
			t.Errorf("%s: %d of %d mutants counted", tt.name, total, len(tt.statuses))
		}
		if !validMutation(s, "src", outcome) {
			t.Errorf("%s: the summary does not validate: %+v", tt.name, s)
		}
	}
}

// TestMutationRejectsReports gives no credit to a report that is missing,
// broken or about something else.
func TestMutationRejectsReports(t *testing.T) {
	valid := mutationJSON("Killed")
	replace := func(old, new string) string {
		if !strings.Contains(valid, old) {
			t.Fatalf("no %q in the report", old)
		}
		return strings.Replace(valid, old, new, 1)
	}
	for name, tt := range map[string]struct{ report, selector, reason string }{
		"not JSON":         {"<xml/>", "src", "not valid JSON"},
		"unknown schema":   {replace(`"2"`, `"3.0"`), "src", "schema version"},
		"no files":         {`{"schemaVersion":"1","files":{}}`, "src", "lists no files"},
		"no mutants":       {`{"schemaVersion":"1","files":{"src/a.js":{}}}`, "src", "no mutants list"},
		"unknown status":   {replace("Killed", "Zapped"), "src", "unknown mutant status"},
		"no location":      {replace(`"line":1`, `"line":0`), "src", "no mutator or location"},
		"no ID":            {replace(`"id":"1"`, `"id":""`), "src", "mutant ID"},
		"repeated ID":      {strings.Replace(mutationJSON("Killed", "Killed"), `"id":"2"`, `"id":"1"`, 1), "src", "mutant ID"},
		"other file":       {valid, "src/b.js", "outside the selected"},
		"sibling prefix":   {valid, "sr", "outside the selected"},
		"parent directory": {replace("src/a.js", "../a.js"), "src", "outside this checkout"},
		"other checkout":   {replace(`"files"`, `"projectRoot":"/elsewhere","files"`), "src", "outside this checkout"},
	} {
		outcome, s := judgeMutation(tt.report, mutationPlan(tt.selector, 50), 0)
		if outcome != "ERROR" || !strings.Contains(s.Error, tt.reason) || s.Killed != 0 || !validMutation(s, tt.selector, outcome) {
			t.Errorf("%s: %s %+v", name, outcome, s)
		}
	}
	zero := 0
	plan := mutationPlan("src", 50)
	file := reportFile{"mutation.json", []byte(valid)}
	for name, got := range map[string]func() (string, *MutationSummary){
		"no report": func() (string, *MutationSummary) { return mutationOutcome(nil, nil, plan, "PASSED", &zero) },
		"two reports": func() (string, *MutationSummary) {
			return mutationOutcome([]reportFile{file, file}, nil, plan, "PASSED", &zero)
		},
		"unreadable": func() (string, *MutationSummary) {
			return mutationOutcome([]reportFile{file}, errors.New("too large"), plan, "PASSED", &zero)
		},
		"not started": func() (string, *MutationSummary) { return mutationOutcome([]reportFile{file}, nil, plan, "ERROR", nil) },
	} {
		if outcome, s := got(); outcome != "ERROR" || s.Error == "" {
			t.Errorf("%s: %s %+v", name, outcome, s)
		}
	}
	if outcome, s := mutationOutcome([]reportFile{file}, nil, plan, "TIMEOUT", nil); outcome != "TIMEOUT" || s.Error == "" || s.Killed != 0 {
		t.Errorf("timeout: %s %+v", outcome, s)
	}

	dir := t.TempDir()
	kind := reportKinds[mutationFormat]
	for _, name := range []string{"a.json", "notes.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("{}"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if reports, err := kind.readDirectory(dir); err != nil || len(reports) != 1 {
		t.Fatalf("one report: %v %v", reports, err)
	}
	kind.limit = 1
	if _, err := kind.readDirectory(dir); err == nil {
		t.Fatal("an oversized report must be rejected")
	}
	kind = reportKinds[mutationFormat]
	if err := os.WriteFile(filepath.Join(dir, "b.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := kind.readDirectory(dir); err == nil {
		t.Fatal("two reports must be rejected")
	}
}

func TestMutatedPaths(t *testing.T) {
	for _, tt := range []struct{ name, projectRoot, root, want string }{
		{"src/a.js", "", "/work", "src/a.js"},
		{"src/a.js", "/work/web", "/work", "web/src/a.js"},
		{"/work/src/a.js", "/work", "/work", "src/a.js"},
		{`src\a.cs`, `c:\Repo`, `C:\repo`, "src/a.cs"},
		{"src/a.js", "/workspace", "/work", ""},
		{"../../etc/a.js", "/work/web", "/work", ""},
		{"/etc/a.js", "", "/work", ""},
	} {
		if got, ok := mutatedPath(tt.name, tt.projectRoot, tt.root); ok != (tt.want != "") || ok && got != tt.want {
			t.Errorf("%+v: %q %v", tt, got, ok)
		}
	}
}

// TestMutationSummaryBounds keeps the counts exact when the listed mutants are
// limited, and rejects summaries that contradict themselves or their result.
func TestMutationSummaryBounds(t *testing.T) {
	statuses := append(slices.Repeat([]string{"NoCoverage"}, mutantDetailLimit), "Survived", "Killed")
	report := strings.Replace(mutationJSON(statuses...), `"status":"Survived"`, `"status":"Survived","coveredBy":["1","2","3","4","5","6","7"]`, 1)
	outcome, s := judgeMutation(report, mutationPlan("src/a.js", 60), 0)
	if outcome != "FAILED" || s.NoCoverage != mutantDetailLimit || len(s.Mutants) != mutantDetailLimit || s.Omitted != 1 ||
		s.Mutants[0].Status != "Survived" || len(s.Mutants[0].Tests) != mutantTestLimit || s.Mutants[0].TestCount != 7 {
		t.Fatalf("%s %+v", outcome, s)
	}
	lines := MutationLines(s)
	if lines[0] != "Mutation score: 50.00% (minimum 60%), 1 killed, 1 survived, 100 without coverage" ||
		lines[1] != "Survived src/a.js:101:2 M, covered by 1, 2, 3, 4, 5 and 2 more" || lines[len(lines)-1] != "1 more mutants not listed" {
		t.Fatalf("lines: %q ... %q", lines[:2], lines[len(lines)-1])
	}
	if !validMutation(s, "src/a.js", "FAILED") || !validMutation(nil, "x", "PASSED") {
		t.Fatal("a valid summary was rejected")
	}
	for name, change := range map[string]func(*MutationSummary){
		"score":     func(s *MutationSummary) { score := 90.0; s.Score = &score },
		"no score":  func(s *MutationSummary) { s.Score = nil },
		"minimum":   func(s *MutationSummary) { s.MinimumScore = 0 },
		"met":       func(s *MutationSummary) { s.MinimumScore = 50 },
		"negative":  func(s *MutationSummary) { s.Ignored = -1 },
		"omitted":   func(s *MutationSummary) { s.Omitted = 0 },
		"pending":   func(s *MutationSummary) { s.Pending, s.Omitted = 1, 2 },
		"error":     func(s *MutationSummary) { s.Error = "x" },
		"file":      func(s *MutationSummary) { s.Mutants[0].File = "other.js" },
		"status":    func(s *MutationSummary) { s.Mutants[0].Status = "Killed" },
		"null list": func(s *MutationSummary) { s.Mutants = nil },
	} {
		changed, err := decodeMutation(encodeMutation(s))
		if err != nil {
			t.Fatal(err)
		}
		change(changed)
		if validMutation(changed, "src/a.js", "FAILED") {
			t.Errorf("%s: accepted", name)
		}
	}
	for _, result := range []string{"PASSED", "ERROR", "TIMEOUT", "SKIPPED"} {
		if validMutation(s, "src/a.js", result) {
			t.Errorf("a failing summary was accepted for %s", result)
		}
	}
}

// TestMutationMigration upgrades a schema 10 database: older evidence reads
// without a report, and new evidence keeps its summary.
func TestMutationMigration(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err = migrate(ctx, conn, "demo"); err != nil {
		t.Fatal(err)
	}
	insert := `INSERT INTO verification_evidence(criterion_id,revision,selector,profile,plan_hash,environment_hash,command_json,result,duration_ms,evidence_uid,recorded_at`
	if _, err = conn.ExecContext(ctx, `ALTER TABLE verification_evidence DROP COLUMN mutation_json; `+dropHistorySchema+` DROP TABLE agent_request; PRAGMA user_version=10;`+
		insert+`) VALUES(1,'old','src','mutants','plan','env','[]','PASSED',1,'old','2026-01-01T00:00:00.000Z')`); err != nil {
		t.Fatal(err)
	}
	read := func(version int) []HistoricalEvidence {
		t.Helper()
		row := CriterionDetails{rowID: 1}
		if err := readEvidence(ctx, conn, []*CriterionDetails{&row}, version); err != nil {
			t.Fatal(err)
		}
		return row.Evidence
	}
	if e := read(10); len(e) != 1 || e[0].Mutation != nil {
		t.Fatalf("schema 10: %+v", e)
	}
	if err = migrate(ctx, conn, "demo"); err != nil {
		t.Fatal(err)
	}
	_, summary := judgeMutation(mutationJSON("Killed", "Survived"), mutationPlan("src", 80), 0)
	if _, err = conn.ExecContext(ctx, insert+`,mutation_json) VALUES(1,'new','src','mutants','plan','env','[]','FAILED',1,'new','2999-01-01T00:00:00.000Z',?)`, encodeMutation(summary)); err != nil {
		t.Fatal(err)
	}
	e := read(schemaVersion)
	if len(e) != 2 || !reflect.DeepEqual(e[0].Mutation, summary) || e[1].Mutation != nil {
		t.Fatalf("schema %d: %+v", schemaVersion, e)
	}
	encoded, err := json.Marshal(mutationError(80, "no report"))
	if err != nil || !strings.Contains(string(encoded), `"score":null`) || !strings.Contains(string(encoded), `"mutants":[]`) {
		t.Fatalf("an unknown score must be null: %s %v", encoded, err)
	}
}

// TestReportText keeps text from other tools printable on one line.
func TestReportText(t *testing.T) {
	if got := clip("a\x1b[2J  b\r\nc\u009b1m\xff"); got != "a[2J b c1m" {
		t.Fatalf("unexpected text: %q", got)
	}
	lines := MutationLines(&MutationSummary{Error: "a\x1b[2J\nb", Mutants: []Mutant{{Status: "Survived", File: "src/\x1b[31m.js", Line: 1, Column: 2, Mutator: "M"}}})
	if want := []string{"Mutation error: a[2J b", "Survived src/[31m.js:1:2 M"}; !slices.Equal(lines, want) {
		t.Fatalf("unexpected lines: %q", lines)
	}
}
