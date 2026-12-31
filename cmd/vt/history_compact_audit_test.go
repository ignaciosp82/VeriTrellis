package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"veritrellis/internal/project"
)

// The first planned check has no observation but still identifies the process.
// Two other criteria consume the same observation, each with its own evidence.
func TestCompactGroupAudit(t *testing.T) {
	p := newRequestProject(t, selectorGo+"group_by_package=true\n")
	cases := []struct{ test, result, state string }{
		{"TestMissing", "ERROR", "PENDING"},
		{"TestOne", "PASSED", "VERIFIED"},
		{"TestFail", "FAILED", "FAILED"},
		{"TestSkip", "SKIPPED", "PENDING"},
		{"TestTwo", "PASSED", "VERIFIED"},
		{"TestThree", "PASSED", "VERIFIED"},
		{"TestFour", "PASSED", "VERIFIED"},
		{"TestFive", "PASSED", "VERIFIED"},
		{"TestSix", "PASSED", "VERIFIED"},
		{"TestOne", "PASSED", "VERIFIED"},
	}
	spec := "## Requirements\n\n### Requirement: ORD-001 Orders\n"
	mapping := "requirements:\n  - id: ORD-001\n    criteria:\n"
	for i, c := range cases {
		spec += fmt.Sprintf("\n#### Scenario: ORD-001-%02d Case %d\n", i+1, i+1)
		mapping += fmt.Sprintf("      - id: ORD-001-%02d\n        tests: [example.org/cart::%s]\n", i+1, c.test)
	}
	p.write("openspec/specs/orders/spec.md", spec)
	p.write("mapping.yaml", mapping)
	p.write("go.mod", "module example.org/cart\n\ngo 1.22\n")
	p.write("cart_test.go", `package cart
import "testing"
func TestOne(t *testing.T) {}
func TestFail(t *testing.T) { t.Fail() }
func TestSkip(t *testing.T) { t.Skip() }
func TestTwo(t *testing.T) {}
func TestThree(t *testing.T) {}
func TestFour(t *testing.T) {}
func TestFive(t *testing.T) {}
func TestSix(t *testing.T) {}
`)
	p.commit("Mixed compact group")
	p.ok("requirements", "import", "--apply")
	approval := approveAll(t, p)
	db := diagnosticsDB(t, p)
	count := func(query string, want int) {
		t.Helper()
		var n int
		if err := db.QueryRow("SELECT count(*) FROM " + query).Scan(&n); err != nil || n != want {
			t.Fatalf("%s: got %d want %d, err=%v", query, n, want, err)
		}
	}
	exec := func(query string) {
		t.Helper()
		if _, err := db.Exec(query); err != nil {
			t.Fatal(err)
		}
	}
	verify := func(attempt int) {
		t.Helper()
		out, err := p.vt("verify", "--all", "--approve", approval)
		if err == nil || !strings.Contains(out, "Ran 1 distinct check command for 10 checks") || !strings.Contains(err.Error(), "3 of 10") {
			t.Fatalf("mixed run: %s %v", out, err)
		}
		var history project.RequirementHistory
		if err := json.Unmarshal([]byte(p.ok("history", "--format", "json", "ORD-001")), &history); err != nil || len(history.Entries) != attempt*len(cases) {
			t.Fatalf("history: %v %+v", err, history)
		}
		var status project.Status
		if err := json.Unmarshal([]byte(p.ok("status", "--format", "json")), &status); err != nil || len(status.Requirements) != 1 || status.Requirements[0].State != "FAILED" || len(status.Requirements[0].Criteria) != len(cases) {
			t.Fatalf("status: %v %+v", err, status)
		}
		seen := map[int64]bool{}
		for i, e := range history.Entries {
			j := i % len(cases)
			c := cases[j]
			wantPrevious := ""
			if i >= len(cases) {
				wantPrevious = c.result
			}
			if seen[e.ID] || e.ID <= 0 || e.Criterion != fmt.Sprintf("ORD-001-%02d", j+1) || e.Selector != "example.org/cart::"+c.test || e.Result != c.result || e.PreviousResult != wantPrevious {
				t.Fatalf("attempt %d, entry %d: %+v", attempt, i, e)
			}
			seen[e.ID] = true
			if i >= (attempt-1)*len(cases) {
				current := status.Requirements[0].Criteria[j]
				if current.ID != e.Criterion || current.State != c.state || len(current.Checks) != 1 || len(current.Checks[0].Evidence) != 1 || current.Checks[0].Evidence[0].ID != e.ID {
					t.Fatalf("incorrect latest status: %+v for %+v", current, e)
				}
			}
		}
		count("history_compact_group", attempt)
		count("history_compact_link", 9*attempt)
		count("history_automated WHERE history_run IS NULL AND result='ERROR'", attempt)
		count("history_automated WHERE history_run IS NOT NULL", 9*attempt)
		count(`(SELECT history_run FROM history_automated WHERE history_run IS NOT NULL
 GROUP BY history_run HAVING count(DISTINCT history_process)=1 AND count(DISTINCT history_result)=8)`, attempt)
		count(`history_automated e JOIN verification_evidence r ON r.evidence_uid=e.history_result
 WHERE e.selector=r.selector AND e.result=r.result`, 9*attempt)
		count("pragma_foreign_key_check", 0)
		d := checkHistoryDiagnostics(t, p, int64(attempt), 0)
		if d.StoredBytes <= 0 || d.LogicalBytes != d.StoredBytes+d.DeduplicationSavedBytes+d.CompressionSavedBytes || (attempt == 2 && d.DeduplicationSavedBytes <= 0) {
			t.Fatalf("incorrect accounting: %+v", d.HistoryStorage)
		}
	}
	verify(1)
	before := p.ok("history", "--format", "json", "ORD-001")
	exec(`CREATE TRIGGER ignore_link BEFORE INSERT ON history_compact_link
 WHEN (SELECT count(*) FROM history_compact_link)=12 BEGIN SELECT RAISE(IGNORE); END`)
	out, err := p.vt("verify", "--all", "--approve", approval)
	if err == nil || strings.Contains(out, "Ran 1 distinct check command") {
		t.Fatalf("failed transaction reported completed checks: %s %v", out, err)
	}
	count("verification_evidence", 10)
	count("history_compact_link", 9)
	count("history_compact_group", 1)
	count("history_run", 1)
	if p.ok("history", "--format", "json", "ORD-001") != before {
		t.Fatal("rolled-back publication changed prior evidence")
	}
	exec("DROP TRIGGER ignore_link")
	verify(2)
	compact := p.ok("history", "--format", "json", "ORD-001")
	exec(restoreLegacyHistorySQL)
	if legacy := p.ok("history", "--format", "json", "ORD-001"); legacy != compact {
		t.Fatalf("compact retry history differs from legacy: %s vs %s", compact, legacy)
	}
	p.ok("init")
	if upgraded := p.ok("history", "--format", "json", "ORD-001"); upgraded != compact {
		t.Fatal("upgrading changed compact retry history")
	}
}
