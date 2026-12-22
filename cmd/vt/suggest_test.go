package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"veritrellis/internal/project"
)

// TestSuggestionDecisions dismisses and accepts suggestions of the local
// provider. Neither one supplies evidence.
func TestSuggestionDecisions(t *testing.T) {
	p := newRequestProject(t, "[suggestions]\nprovider = \"local\"")
	p.write("openspec/specs/orders/spec.md", "## Requirements\n\n### Requirement: ORD-001 Orders\n\n"+
		"#### Scenario: ORD-001-01 Accept\n\n#### Scenario: ORD-001-02 Refuse\n\n"+
		"#### Scenario: ORD-001-03 Refund a cancelled order\n\n- **WHEN** the customer cancels a paid order\n- **THEN** the full amount is refunded\n\n"+
		"#### Scenario: ORD-001-04 Something unrelated\n")
	p.write("tests/test_orders.py", "def test_cancelled_order_is_refunded():\n    assert refund(order) == order.amount\n\n"+
		"def test_order_total():\n    # refund and cancel are covered elsewhere\n    pass\n\ndef test_login():\n    pass\n")
	p.commit("Add tests")
	p.ok("requirements", "import", "--apply")
	const refunded, total = "tests/test_orders.py::test_cancelled_order_is_refunded", "tests/test_orders.py::test_order_total"
	list := func() map[string]project.CriterionSuggestions {
		t.Helper()
		var listed struct {
			Criteria []project.CriterionSuggestions `json:"criteria"`
		}
		if err := json.Unmarshal([]byte(p.ok("suggest", "--format", "json")), &listed); err != nil {
			t.Fatal(err)
		}
		result := map[string]project.CriterionSuggestions{}
		for _, item := range listed.Criteria {
			result[item.Criterion] = item
		}
		return result
	}
	mapping := func() string {
		data, err := os.ReadFile(filepath.Join(p.root, "mapping.yaml"))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	original := mapping()
	first := p.ok("suggest")
	if first != p.ok("suggest") {
		t.Fatal("the local provider is not deterministic")
	}
	listed := list()
	candidates := listed["ORD-001-03"].Suggestions
	if len(listed) != 2 || len(candidates) != 2 || candidates[0].Selector != refunded || candidates[1].Selector != total || candidates[0].Score <= candidates[1].Score ||
		!strings.Contains(candidates[0].Rationale, "name shares ") || len(listed["ORD-001-04"].Suggestions) != 0 {
		t.Fatalf("unexpected suggestions: %+v", listed)
	}
	if !strings.Contains(first, "ORD-001 / ORD-001-04 Something unrelated\n  No local test matches\nCriteria without tests: 2, with suggestions: 1\n") {
		t.Fatalf("unexpected list:\n%s", first)
	}

	target := func(selector string, args ...string) []string {
		return append([]string{"suggest", "--requirement", "ORD-001", "--criterion", "ORD-001-03", "--selector", selector}, args...)
	}
	p.blocked("is not a current suggestion", target("tests/test_orders.py::test_missing")...)
	p.blocked("is not a current suggestion", target("tests/test_orders.py::test_login", "--dismiss")...)
	p.blocked("already has tests", "suggest", "--requirement", "ORD-001", "--criterion", "ORD-001-01", "--selector", refunded)
	p.blocked("approval does not match", target(refunded, "--approve", "forged")...)
	p.blocked("use vt suggest", target(refunded, "--approve", "x", "--dismiss")...)
	if output := p.ok("requests", "--all"); output != "Requests: 0\n" {
		t.Fatalf("a refused decision was recorded:\n%s", output)
	}

	// Requests that agents left waiting never block a person's own decision.
	fillPendingRequests(t, p.root)

	// A dismissal is remembered and changes no mapping.
	if output := p.ok(target(total, "--dismiss")...); !strings.Contains(output, "Dismissed: ORD-001 / ORD-001-03") || mapping() != original {
		t.Fatalf("unexpected dismissal:\n%s", output)
	}
	if item := list()["ORD-001-03"]; item.Dismissed != 1 || len(item.Suggestions) != 1 {
		t.Fatalf("a dismissed suggestion is listed: %+v", item)
	}

	review := p.ok(target(refunded)...)
	if !strings.Contains(review, "\n+      - id: ORD-001-03\n+        tests: [\""+refunded+"\"]\n") || mapping() != original {
		t.Fatalf("unexpected review:\n%s", review)
	}
	_, approval, _ := strings.Cut(strings.TrimSpace(review), "Approval: ")
	p.write("mapping.yaml", original+"# note\n")
	p.blocked("approval does not match", target(refunded, "--approve", approval)...)
	p.write("mapping.yaml", original)
	if output := p.ok(target(refunded, "--approve", approval)...); !strings.Contains(output, "Changed: mapping.yaml") || !strings.Contains(mapping(), refunded) {
		t.Fatalf("unexpected acceptance:\n%s\n%s", output, mapping())
	}
	p.blocked("already has tests", target(refunded, "--approve", approval)...)
	audit := p.ok("requests", "--all")
	for _, want := range []string{"Kind: suggestion\nState: COMPLETED", "Kind: suggestion\nState: REJECTED", `Tests: ["` + refunded + `"]`, `by "vt suggest"`} {
		if !strings.Contains(audit, want) {
			t.Fatalf("audit lacks %q:\n%s", want, audit)
		}
	}

	// Only a separate successful run supplies evidence.
	p.commit("Link test")
	if len(p.evidence()) != 0 {
		t.Fatal("a decision left evidence")
	}
	state := func() string {
		details, err := project.InspectRequirement(t.Context(), p.root, "ORD-001")
		if err != nil {
			t.Fatal(err)
		}
		if len(details.Criteria[2].Evidence) == 0 {
			return ""
		}
		return details.Criteria[2].Evidence[0].Result
	}
	config, err := os.ReadFile(filepath.Join(p.root, "veritrellis.toml"))
	if err != nil {
		t.Fatal(err)
	}
	p.write("veritrellis.toml", string(config)+"\n[profiles.refund]\nselector = \""+refunded+"\"\ncommand = [\""+filepath.ToSlash(p.executable)+"\", \"-test.run=^$\"]\ntimeout_seconds = 30\n")
	p.commit("Add profile")
	check := []string{"verify", "--requirement", "ORD-001", "--criterion", "ORD-001-03", "--profile", "refund"}
	var preview struct {
		Approval string `json:"approval"`
	}
	if err := json.Unmarshal([]byte(p.ok(append(check[:7:7], "--dry-run", "--format", "json")...)), &preview); err != nil {
		t.Fatal(err)
	}
	if state() != "" {
		t.Fatal("a preview left evidence")
	}
	p.ok(append(check[:7:7], "--approve", preview.Approval)...)
	if state() != "PASSED" {
		t.Fatalf("unexpected evidence: %q", state())
	}

	p.write("mapping.yaml", original)
	p.ok(target(refunded, "--dismiss")...)
	if output := p.ok("suggest"); !strings.Contains(output, "  No other local test matches, 2 suggestions dismissed\n") {
		t.Fatalf("unexpected listing:\n%s", output)
	}

	// No remote provider exists, so asking for one is refused.
	p.write("veritrellis.toml", strings.Replace(string(config), `provider = "local"`, `provider = "https://example.test"`, 1))
	p.blocked("no project data leaves this machine", "suggest")
}

// fillPendingRequests leaves as many requests waiting as agents can.
func fillPendingRequests(t *testing.T, root string) {
	t.Helper()
	ctx := t.Context()
	revision, err := exec.CommandContext(ctx, "git", "-C", root, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", filepath.Join(root, ".veritrellis", "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for i := range 50 {
		if _, err := db.ExecContext(ctx, `INSERT INTO agent_request (request_uid, kind, state, revision, requirement, reason, payload_json)
			VALUES (?, 'verification', 'PENDING', ?, 'ORD-001', 'Check', '{}')`, fmt.Sprintf("pending-%d", i), strings.TrimSpace(string(revision))); err != nil {
			t.Fatal(err)
		}
	}
}
