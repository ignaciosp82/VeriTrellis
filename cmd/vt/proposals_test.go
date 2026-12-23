package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"veritrellis/internal/project"
)

// TestProposalPermissions grants each kind of request on its own.
func TestProposalPermissions(t *testing.T) {
	p := newRequestProject(t, "")
	for setting, tool := range map[string]string{
		"allow_verification_requests":     "request_verification",
		"allow_mapping_proposals":         "propose_mapping",
		"allow_manual_evidence_proposals": "propose_manual_evidence",
	} {
		p.configure("[mcp]\n" + setting + " = true")
		p.commit(setting)
		session := p.connect()
		tools := session.tools()
		want := 11
		if tool == "request_verification" {
			want++ // preview_verification comes with it.
		}
		if len(tools) != want || tools[tool] == nil || tools["get_request"] == nil {
			t.Fatalf("%s offers %d tools", setting, len(tools))
		}
		p.configure("")
		p.commit("Remove " + setting)
		args := map[string]map[string]any{
			"request_verification":    {"requirement": "ORD-001", "reason": "Check"},
			"propose_mapping":         {"requirement": "ORD-001", "criterion": "ORD-001-03", "tests": []string{"accept"}, "reason": "Check"},
			"propose_manual_evidence": {"requirement": "ORD-001", "criterion": "ORD-001-03", "result": "passed", "description": "Seen", "reason": "Check"},
		}
		if _, problem := session.call(tool, args[tool]); !strings.Contains(problem, "mcp."+setting) {
			t.Fatalf("%s kept working without its permission: %q", tool, problem)
		}
	}
	if output := p.ok("requests", "--all"); output != "Requests: 0\n" {
		t.Fatalf("a refused proposal was recorded:\n%s", output)
	}
}

// TestMappingProposal changes the mapping file only when a person approves the
// exact diff, and adds no evidence.
func TestMappingProposal(t *testing.T) {
	p := newRequestProject(t, "[mcp]\nallow_mapping_proposals = true")
	p.write("tests/test_orders.py", "def test_cancel():\n    pass\n")
	session := p.connect()
	read := func() string {
		data, err := os.ReadFile(filepath.Join(p.root, "mapping.yaml"))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	propose := func(criterion string, tests ...string) (project.AgentRequest, string) {
		return session.call("propose_mapping", map[string]any{"requirement": "ORD-001", "criterion": criterion, "tests": tests, "reason": "Covers it"})
	}
	original := read()
	for want, test := range map[string][]string{
		"unknown test selector": {"ORD-001-03", "tests/test_orders.py::test_missing"},
		"already linked":        {"ORD-001-01", "accept"},
		"unknown criterion":     {"ORD-001-09", "accept"},
		"between 1 and 20":      {"ORD-001-03"},
	} {
		if _, problem := propose(test[0], test[1:]...); !strings.Contains(problem, want) {
			t.Fatalf("expected %q, got %q", want, problem)
		}
	}

	first, problem := propose("ORD-001-03", "tests/test_orders.py::test_cancel")
	if problem != "" || first.Kind != "mapping" || first.State != project.RequestPending {
		t.Fatalf("unexpected proposal: %s %+v", problem, first)
	}
	second, problem := propose("ORD-001-02", "tests/test_orders.py::test_cancel")
	if problem != "" || second.ID == first.ID {
		t.Fatalf("proposals for two criteria share a request: %s %+v", problem, second)
	}
	if read() != original {
		t.Fatal("a proposal changed the mapping file")
	}
	review := p.ok("requests", "--id", first.ID)
	for _, want := range []string{
		"--- a/mapping.yaml\n+++ b/mapping.yaml\n@@ ",
		"\n+      - id: ORD-001-03\n+        tests: [\"tests/test_orders.py::test_cancel\"]\n",
		`Note: no profile runs "tests/test_orders.py::test_cancel"`,
	} {
		if !strings.Contains(review, want) {
			t.Fatalf("review lacks %q:\n%s", want, review)
		}
	}
	approval := p.approval(first.ID)
	p.blocked("approval does not match", "requests", "--id", second.ID, "--approve", approval)
	p.blocked("only applies to manual reviews", "requests", "--id", first.ID, "--approve", approval, "--author", "Ana")

	// A change of the file after the review needs another review.
	p.write("mapping.yaml", original+"# note\n")
	p.blocked("approval does not match", "requests", "--id", first.ID, "--approve", approval)
	output := p.ok("requests", "--id", first.ID, "--approve", p.approval(first.ID))
	if !strings.Contains(output, "State: COMPLETED") || !strings.Contains(output, "Changed: mapping.yaml") {
		t.Fatalf("unexpected approval:\n%s", output)
	}
	want := strings.TrimSuffix(original, "\n") + "\n      - id: ORD-001-03\n        tests: [\"tests/test_orders.py::test_cancel\"]\n# note\n"
	if got := read(); got != want {
		t.Fatalf("unexpected mapping file:\n%s\nwant:\n%s", got, want)
	}
	p.blocked("already decided", "requests", "--id", first.ID, "--approve", approval)
	if len(p.evidence()) != 0 {
		t.Fatal("a mapping proposal left evidence")
	}

	// Several proposals can be decided before the commit, and none after it.
	p.ok("requests", "--id", second.ID, "--reject")
	third, problem := propose("ORD-001-01", "refuse")
	if problem != "" {
		t.Fatal(problem)
	}
	approval = p.approval(third.ID)
	p.commit("Apply")
	p.blocked("is stale", "requests", "--id", third.ID, "--approve", approval)
	if done, problem := session.call("get_request", map[string]any{"id": first.ID}); problem != "" || done.Mapping == nil || done.Mapping.File != "mapping.yaml" {
		t.Fatalf("unexpected outcome: %s %+v", problem, done)
	}
}

// TestManualEvidenceProposal records a drafted review only under the name of
// the person who confirms it.
func TestManualEvidenceProposal(t *testing.T) {
	p := newRequestProject(t, "[mcp]\nallow_manual_evidence_proposals = true")
	p.write("mapping.yaml", "requirements:\n  - id: ORD-001\n    criteria:\n      - id: ORD-001-01\n        tests: [accept]\n      - id: ORD-001-03\n        manual: true\n")
	p.commit("Manual criterion")
	session := p.connect()
	propose := func(criterion, result, description string) (project.AgentRequest, string) {
		return session.call("propose_manual_evidence", map[string]any{"requirement": "ORD-001", "criterion": criterion, "result": result, "description": description, "reason": "New screen"})
	}
	reviews := func() []project.ManualEvidence {
		details, err := project.InspectRequirement(t.Context(), p.root, "ORD-001")
		if err != nil {
			t.Fatal(err)
		}
		return details.Criteria[2].ManualEvidence
	}
	for want, input := range map[string][3]string{
		"not configured for manual": {"ORD-001-01", "passed", "Seen"},
		"passed or failed":          {"ORD-001-03", "maybe", "Seen"},
		"a description of at most":  {"ORD-001-03", "passed", " "},
	} {
		if _, problem := propose(input[0], input[1], input[2]); !strings.Contains(problem, want) {
			t.Fatalf("expected %q, got %q", want, problem)
		}
	}
	request, problem := propose("ORD-001-03", "passed", "The order is cancelled\nResult: FAILED")
	if problem != "" || request.Review == nil || request.Review.Result != "PASSED" {
		t.Fatalf("unexpected proposal: %s %+v", problem, request)
	}
	if len(reviews()) != 0 {
		t.Fatal("a proposal recorded evidence")
	}
	review := p.ok("requests", "--id", request.ID)
	if !strings.Contains(review, "Result: PASSED\nObservations: \"The order is cancelled\\nResult: FAILED\"\n") {
		t.Fatalf("unexpected review:\n%s", review)
	}
	approval := p.approval(request.ID)
	p.blocked("--author", "requests", "--id", request.ID, "--approve", approval)
	p.blocked("approval does not match", "requests", "--id", request.ID, "--approve", "forged", "--author", "Ana")
	output := p.ok("requests", "--id", request.ID, "--approve", approval, "--author", "Ana")
	recorded := reviews()
	if len(recorded) != 1 || recorded[0].Author != "Ana" || recorded[0].Result != "PASSED" || !strings.Contains(output, "Manual review: ") {
		t.Fatalf("unexpected review: %+v\n%s", recorded, output)
	}
	p.blocked("already decided", "requests", "--id", request.ID, "--approve", approval, "--author", "Ana")
	if done, problem := session.call("get_request", map[string]any{"id": request.ID}); problem != "" || done.Review.EvidenceID != recorded[0].ID || done.Review.Author != "Ana" {
		t.Fatalf("unexpected outcome: %s %+v", problem, done.Review)
	}
}
