package main

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"veritrellis/internal/project"
)

func TestGroupedAndIsolatedEvidenceParity(t *testing.T) {
	p := newRequestProject(t, groupedGo)
	p.write("go.mod", "module example.org/cart\n\ngo 1.22\n")
	p.write("cart_test.go", `package cart
import "testing"
func TestAdd(t *testing.T) {}
func TestBuy(t *testing.T) { t.Fatal("failed") }
`)
	p.write("mapping.yaml", `requirements:
  - id: ORD-001
    criteria:
      - id: ORD-001-01
        tests: [example.org/cart::TestAdd]
      - id: ORD-001-02
        tests: [example.org/cart::TestBuy]
      - id: ORD-001-03
        tests: [example.org/cart::TestMissing]
`)
	p.commit("Map passing, failing and missing tests")
	grouped := approveAll(t, p)
	var isolated struct{ Approval string }
	if err := json.Unmarshal([]byte(p.ok("verify", "--all", "--isolated", "--dry-run", "--format", "json")), &isolated); err != nil || isolated.Approval == "" {
		t.Fatalf("isolated approval: %v %+v", err, isolated)
	}
	p.blocked("BLOCKED", "verify", "--all", "--approve", isolated.Approval)
	if rows := p.evidence(); len(rows) != 0 {
		t.Fatalf("changed approval recorded %v", rows)
	}

	// Hold revision and mapping fixed. Every run must yield the same criterion
	// states and append a fresh row per selector, including on the grouped retry.
	want := []struct{ selector, result, state string }{
		{"example.org/cart::TestAdd", "PASSED", "VERIFIED"},
		{"example.org/cart::TestBuy", "FAILED", "FAILED"},
		{"example.org/cart::TestMissing", "ERROR", "PENDING"},
	}
	prior := make([][]int64, len(want))
	for attempt := 1; attempt <= 3; attempt++ {
		args := []string{"verify", "--all", "--approve", grouped}
		commands := 1
		if attempt == 2 {
			args = []string{"verify", "--all", "--isolated", "--approve", isolated.Approval}
			commands = 3
		}
		out, err := p.vt(args...)
		if err == nil || !strings.Contains(out, fmt.Sprintf("Ran %d distinct check command", commands)) {
			t.Fatalf("attempt %d: %v %s", attempt, err, out)
		}
		status, err := project.ReadOnlyStatus(t.Context(), p.root)
		if err != nil || len(status.Requirements) != 1 || status.Requirements[0].State != "FAILED" || len(status.Requirements[0].Criteria) != len(want) {
			t.Fatalf("attempt %d status: %v %+v", attempt, err, status)
		}
		history, err := project.InspectRequirement(t.Context(), p.root, "ORD-001")
		if err != nil || len(history.Criteria) != len(want) {
			t.Fatalf("attempt %d history: %v %+v", attempt, err, history)
		}
		seen := map[int64]bool{}
		for i, w := range want {
			c := history.Criteria[i]
			s := status.Requirements[0].Criteria[i]
			if c.ID != fmt.Sprintf("ORD-001-%02d", i+1) || s.ID != c.ID || s.State != w.state || len(c.Evidence) != attempt || len(s.Checks) != 1 || len(s.Checks[0].Evidence) != 1 {
				t.Fatalf("attempt %d: %+v %+v", attempt, c, s)
			}
			current := s.Checks[0].Evidence[0]
			if s.Checks[0].State != w.state || s.Checks[0].Selector != w.selector || current.ID != c.Evidence[0].ID || current.Result != w.result {
				t.Fatalf("attempt %d current check: %+v", attempt, s)
			}
			for j, row := range c.Evidence {
				if row.ID <= 0 || seen[row.ID] || row.Selector != w.selector || row.Result != w.result || row.Revision != status.Revision || j > 0 && row.ID != prior[i][j-1] {
					t.Fatalf("attempt %d %s row %d: %+v", attempt, c.ID, j, row)
				}
				seen[row.ID] = true
			}
			prior[i] = append([]int64{current.ID}, prior[i]...)
		}
	}
}

func TestGroupedMissingReportAfterApprovalChange(t *testing.T) {
	p := newRequestProject(t, "")
	// A successful process that produces no XML cannot attest to either case.
	p.configure(fmt.Sprintf(`
[reusable_profiles.xml]
command = [%q, "-test.run=^$", "--", "{report_dir}"]
result_format = "junit-xml"
match_prefix = "cart::"
timeout_seconds = 30
group_by_command = true
`, filepath.ToSlash(p.executable)))
	p.write("mapping.yaml", `requirements:
  - id: ORD-001
    criteria:
      - id: ORD-001-01
        tests: [cart::adds]
      - id: ORD-001-02
        tests: [cart::buys]
`)
	p.commit("Map JUnit cases")
	old := approveAll(t, p)
	p.write("revision.txt", "changed")
	p.commit("Invalidate the approval")
	p.blocked("BLOCKED", "verify", "--all", "--approve", old)
	if len(p.evidence()) != 0 {
		t.Fatal("stale approval recorded evidence")
	}
	out, err := p.vt("verify", "--all", "--approve", approveAll(t, p))
	rows := p.evidence()
	if err == nil || !strings.Contains(out, "Ran 1 distinct check command for 2 checks") || len(rows) != 2 || rows[0].Result != "ERROR" || rows[1].Result != "ERROR" {
		t.Fatalf("missing report: %v %s %+v", err, out, rows)
	}
}
