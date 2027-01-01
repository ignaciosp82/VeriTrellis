package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"veritrellis/internal/project"
)

const requestGrants = allowRequests + "\nallow_mapping_proposals = true\nallow_manual_evidence_proposals = true"

func scopedRequests(t *testing.T) (requestProject, string) {
	t.Helper()
	p := newRequestProject(t, requestGrants)
	marker := filepath.Join(t.TempDir(), "executions")
	cfg := readFile(t, filepath.Join(p.root, "veritrellis.toml"))
	p.write("veritrellis.toml", strings.Replace(cfg, `"-test.run=^$"`, fmt.Sprintf(`"-test.run=^TestVerificationSubprocess$", "--", "count", %q`, filepath.ToSlash(marker)), 1))
	p.write("mapping.yaml", "requirements:\n  - id: ORD-001\n    criteria:\n      - id: ORD-001-01\n        tests: [accept]\n      - id: ORD-001-03\n        manual: true\n")
	p.commit("Scoped requests")
	p.ok("requirements", "import", "--apply")
	return p, marker
}

func TestMCPRequestPermissions(t *testing.T) {
	p, marker := scopedRequests(t)
	s := p.connect()
	kinds := []struct {
		setting, tool string
		args          map[string]any
	}{
		{"allow_verification_requests", "request_verification", map[string]any{"requirement": "ORD-001", "criterion": "ORD-001-01", "reason": "check"}},
		{"allow_mapping_proposals", "propose_mapping", map[string]any{"requirement": "ORD-001", "criterion": "ORD-001-02", "tests": []string{"refuse"}, "reason": "link"}},
		{"allow_manual_evidence_proposals", "propose_manual_evidence", map[string]any{"requirement": "ORD-001", "criterion": "ORD-001-03", "description": "Private observations", "result": "passed", "reason": "review"}},
	}
	ids := []string{}
	for _, k := range kinds {
		r, problem := s.call(k.tool, k.args)
		if problem != "" || r.ID == "" {
			t.Fatal(k.tool, problem)
		}
		ids = append(ids, r.ID)
	}
	other := newRequestProject(t, requestGrants)
	foreign := other.connect()
	for _, id := range ids {
		if r, problem := foreign.call("get_request", map[string]any{"id": id}); problem == "" || r.ID != "" {
			t.Fatal("cross-project request")
		}
	}
	if other.ok("requests", "--all") != "Requests: 0\n" || len(other.evidence()) != 0 {
		t.Fatal("foreign state changed")
	}
	before := p.ok("requests", "--all", "--format", "json")
	mapping := readFile(t, filepath.Join(p.root, "mapping.yaml"))
	for i, k := range kinds {
		p.configure("[mcp]\n" + k.setting + " = true")
		limited := p.connect()
		for j, id := range ids {
			for _, session := range []requestSession{s, limited} {
				r, problem := session.call("get_request", map[string]any{"id": id})
				if i == j && (problem != "" || r.ID != id) {
					t.Fatalf("allowed %s: %s", k.tool, problem)
				}
				if i != j && (problem == "" || r.ID != "") {
					t.Errorf("%s exposed %s", k.tool, kinds[j].tool)
				}
			}
			if i != j {
				if _, problem := s.call(kinds[j].tool, kinds[j].args); problem == "" {
					t.Error("accepted disabled tool")
				}
			}
		}
		p.configure(requestGrants)
		if _, problem := limited.call("get_request", map[string]any{"id": ids[(i+1)%3]}); problem == "" {
			t.Error("session gained new grant")
		}
	}
	p.configure("")
	if _, problem := s.call("preview_verification", map[string]any{"requirement": "ORD-001"}); problem == "" {
		t.Fatal("revoked preview")
	}
	for _, id := range ids {
		if _, problem := s.call("get_request", map[string]any{"id": id}); problem == "" {
			t.Error("revoked read")
		}
	}
	if p.ok("requests", "--all", "--format", "json") != before || readFile(t, filepath.Join(p.root, "mapping.yaml")) != mapping || len(p.evidence()) != 0 {
		t.Fatal("state changed")
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatal("unexpected execution")
	}
}

func TestMCPApprovalScope(t *testing.T) {
	p, marker := scopedRequests(t)
	ctx := t.Context()
	request, err := project.ProposeReview(ctx, p.root, project.ReviewProposal{Requirement: "ORD-001", Criterion: "ORD-001-03", Description: "reviewed", Result: "passed", Reason: "review"})
	if err != nil {
		t.Fatal(err)
	}
	plan, err := project.PrepareRequest(ctx, p.root, request.ID)
	if err != nil {
		t.Fatal(err)
	}
	approval := plan.Approval()
	q := requestProject{t, t.TempDir(), p.executable}
	p.git("clone", "--quiet", p.root, q.root)
	if err := os.MkdirAll(filepath.Join(q.root, ".veritrellis"), 0700); err != nil {
		t.Fatal(err)
	}
	db := diagnosticsDB(t, p)
	if _, err := db.Exec("VACUUM INTO ?", filepath.ToSlash(filepath.Join(q.root, ".veritrellis", "state.db"))); err != nil {
		t.Fatal(err)
	}
	if q.approval(request.ID) == approval {
		t.Error("approval transferable to clone")
	}
	if _, err := q.vt("requests", "--id", request.ID, "--approve", approval, "--author", "Reviewer"); err == nil {
		t.Error("accepted foreign approval")
	}
	p.write("advance.txt", "next")
	p.commit("advance")
	if _, err := plan.ConfirmReview(ctx, approval, "Reviewer"); err == nil {
		t.Error("accepted stale prepared plan")
	}
	for _, workspace := range []requestProject{p, q} {
		var state string
		var n int
		if err := diagnosticsDB(t, workspace).QueryRow("SELECT state,(SELECT count(*) FROM manual_evidence) FROM agent_request WHERE request_uid=?", request.ID).Scan(&state, &n); err != nil || state != "PENDING" || n != 0 {
			t.Errorf("changed decision: %s %d %v", state, n, err)
		}
	}
	// The stored decision must still describe the reviewed request at claim time.
	local, err := project.PrepareRequest(ctx, q.root, request.ID)
	if err != nil {
		t.Fatal(err)
	}
	cloneDB := diagnosticsDB(t, q)
	if _, err := cloneDB.Exec("UPDATE agent_request SET reason='changed after review' WHERE request_uid=?", request.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := local.ConfirmReview(ctx, local.Approval(), "Reviewer"); err == nil {
		t.Fatal("claimed a changed request")
	}
	current, err := project.ReadAgentRequest(ctx, q.root, request.ID)
	if err != nil || current.State != project.RequestPending || current.Reason != "changed after review" {
		t.Fatal("denial changed request", err)
	}
	fresh := q.approval(request.ID)
	q.ok("requests", "--id", request.ID, "--approve", fresh, "--author", "Reviewer")
	q.blocked("already decided", "requests", "--id", request.ID, "--approve", fresh, "--author", "Reviewer")
	var reviews int
	if err := cloneDB.QueryRow("SELECT count(*) FROM manual_evidence").Scan(&reviews); err != nil || reviews != 1 {
		t.Fatal("approval replay", reviews, err)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatal("unexpected execution")
	}
}
