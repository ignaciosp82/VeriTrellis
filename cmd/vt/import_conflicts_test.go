package main

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"veritrellis/internal/project"
)

func TestReimportAmbiguousHeadings(t *testing.T) {
	const openPath = "openspec/specs/login/spec.md"
	const kitPath = "specs/001-login/spec.md"
	const openSpec = "## Purpose\nLogin\n## Requirements ##\n### requirement: AUTH-001 Login\nIt SHALL check credentials.\n" +
		"####\tSCENARIO: AUTH-001-01 Accept ####\n- **THEN** allow access\n" +
		"#### AUTH-001-02 Deny\n- **THEN** block access\n"
	const specKit = `# Feature Specification: Login
## User Scenarios & Testing
### User Story 1: Login
**Acceptance Scenarios**:
1. Accept
2) Deny
## Requirements
### Functional Requirements
- **FR-001**: Login
### Sessions
- FR-001a — Logout
`
	p := everydayProject{t, t.TempDir()}
	p.write(openPath, openSpec)
	p.write(kitPath, specKit)
	p.write("veritrellis.toml", "[paths]\nspecifications = [\""+openPath+"\", \""+kitPath+"\"]\n")
	p.ok("init")
	p.ok("requirements", "import", "--apply")

	want := map[string][]string{
		"AUTH-001":           {"AUTH-001-01", "AUTH-001-02"},
		kitPath + "#story-1": {"scenario-1", "scenario-2"},
		kitPath + "#FR-001":  nil,
		kitPath + "#FR-001a": nil,
	}
	checkStatus := func() {
		t.Helper()
		var status project.Status
		if err := json.Unmarshal([]byte(p.ok("status", "--format", "json")), &status); err != nil {
			t.Fatal(err)
		}
		if len(status.Requirements) != len(want) || status.RequirementCounts["NEEDS_REVIEW"] != len(want) || status.CriterionCounts["PENDING"] != 4 {
			t.Fatalf("unexpected status: %+v", status)
		}
		seen := map[string]bool{}
		for _, r := range status.Requirements {
			ids, ok := want[r.ID]
			if !ok || seen[r.ID] || r.State != "NEEDS_REVIEW" {
				t.Fatalf("unexpected requirement: %+v", r)
			}
			seen[r.ID] = true
			var got []string
			for _, c := range r.Criteria {
				if c.State != "PENDING" {
					t.Fatalf("unexpected criterion: %+v", c)
				}
				got = append(got, c.ID)
			}
			if !slices.Equal(got, ids) {
				t.Fatalf("%s criteria %v, want %v", r.ID, got, ids)
			}
		}
	}
	checkStatus()
	for _, tc := range []struct{ source, original, from, to, id, reason string }{
		{openPath, openSpec, "#### AUTH-001-02 Deny", "#### Scenario:", "AUTH-001", "empty or duplicate scenario heading"},
		{openPath, openSpec, "AUTH-001-02", "AUTH-001-01", "AUTH-001", "empty or duplicate scenario heading"},
		{kitPath, specKit, "2) Deny", "1) Deny", kitPath + "#story-1", "empty or duplicate scenario heading"},
		{kitPath, specKit, "FR-001a", "FR-001", kitPath + "#FR-001", "duplicate requirement in the same document"},
	} {
		p.write(tc.source, strings.Replace(tc.original, tc.from, tc.to, 1))
		preview := p.ok("requirements", "import")
		applied, err := p.vt("requirements", "import", "--apply")
		if err == nil || err.Error() != "resolve the import conflicts before applying" {
			t.Fatalf("%s: expected conflict, got %v\n%s", tc.to, err, applied)
		}
		for _, output := range []string{preview, applied} {
			if !strings.Contains(output, "conflict "+tc.id+" ") || !strings.Contains(output, "\n  "+tc.reason+"\n") {
				t.Fatalf("%s: wrong diagnostic:\n%s", tc.to, output)
			}
		}
		checkStatus()
		p.write(tc.source, tc.original)
	}
	plan := p.ok("requirements", "import", "--apply")
	for id := range want {
		if !strings.Contains(plan, "unchanged "+id+" ") {
			t.Fatalf("expected unchanged %s:\n%s", id, plan)
		}
	}
	checkStatus()
}
