package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"veritrellis/internal/project"
)

const groupedGo = selectorGo + "group_by_package = true\n"

// newGroupedRequestProject maps two Go tests of one package to three criteria.
func newGroupedRequestProject(t *testing.T, settings string) requestProject {
	t.Helper()
	p := newRequestProject(t, allowRequests+"\n"+settings)
	p.write("go.mod", "module example.org/cart\n\ngo 1.22\n")
	p.write("cart_test.go", "package cart\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {}\nfunc TestBuy(t *testing.T) {}\nfunc TestSell(t *testing.T) {}\n")
	p.write("mapping.yaml", `requirements:
  - id: ORD-001
    criteria:
      - id: ORD-001-01
        tests: ["example.org/cart::TestAdd"]
      - id: ORD-001-02
        tests: ["example.org/cart::TestBuy"]
      - id: ORD-001-03
        tests: ["example.org/cart::TestAdd"]
`)
	p.commit("Map Go tests")
	return p
}

func (s requestSession) preview(args map[string]any) project.VerificationPreview {
	s.t.Helper()
	var preview project.VerificationPreview
	if problem := s.read("preview_verification", args, &preview); problem != "" {
		s.t.Fatal(problem)
	}
	return preview
}

func requestedProfiles(checks []project.RequestedCheck) []string {
	names := []string{}
	for _, check := range checks {
		names = append(names, check.Criterion+" "+check.Profile)
	}
	return names
}

// TestVerificationRequestPreview resolves the same selection as the CLI, shows
// ambiguity with its candidates and records nothing.
func TestVerificationRequestPreview(t *testing.T) {
	overlap := groupedGo + strings.Replace(selectorGo, ".unit]", ".other]", 1)
	overlap = strings.Replace(overlap, "timeout_seconds = 30\n", "timeout_seconds = 30\n[reusable_profiles.unit.checks.buy]\nselector = \"example.org/cart::TestBuy\"\n", 1)
	overlap = strings.Replace(overlap, "group_by_package = true\n", "", 1)
	p := newGroupedRequestProject(t, overlap)
	session := p.connect()
	preview := session.preview(map[string]any{"requirement": "ORD-001"})
	if got := requestedProfiles(preview.Checks); !slices.Equal(got, []string{"ORD-001-02 buy"}) || len(preview.Blocked) != 2 {
		t.Fatalf("unexpected preview: %+v", preview)
	}
	blocked := preview.Blocked[0]
	if blocked.Criterion != "ORD-001-01" || blocked.Selector != "example.org/cart::TestAdd" || !slices.Equal(blocked.Candidates, []string{"other", "unit"}) || !strings.Contains(blocked.Reason, "ambiguous selector") {
		t.Fatalf("unexpected ambiguity: %+v", blocked)
	}
	if _, problem := session.call("request_verification", map[string]any{"requirement": "ORD-001", "reason": "Check"}); !strings.Contains(problem, "BLOCKED: ORD-001 / ORD-001-01: ambiguous selector") || !strings.Contains(problem, "other, unit") || !strings.Contains(problem, "1 more") {
		t.Fatalf("unexpected answer to an ambiguous request: %s", problem)
	}

	// Naming a group settles the ambiguity as vt verify --profile does. A named
	// check keeps precedence over the group.
	preview = session.preview(map[string]any{"requirement": "ORD-001", "profile": "other"})
	want := []string{"ORD-001-01 other:example.org/cart::TestAdd", "ORD-001-03 other:example.org/cart::TestAdd"}
	if got := requestedProfiles(preview.Checks); !slices.Equal(got, want) || len(preview.Blocked) != 0 || len(preview.Excluded) != 1 || !strings.Contains(preview.Excluded[0].Reason, "buy runs this test") {
		t.Fatalf("unexpected group preview: %+v", preview)
	}
	cli, _ := selectorPreview(t, p, "--requirement", "ORD-001", "--criterion", "ORD-001-01", "--profile", "other")
	if check := preview.Checks[0]; cli.Profile != check.Profile || cli.Selector != check.Selector || !slices.Equal(cli.Command[1:], check.Command[1:]) {
		t.Fatalf("the preview differs from the CLI: %+v and %+v", check, cli)
	}
	for problem, args := range map[string]map[string]any{
		"unknown verification profile": {"requirement": "ORD-001", "profile": "missing"},
		"unknown criterion":            {"requirement": "ORD-001", "criterion": "ORD-001-09"},
		"command":                      {"requirement": "ORD-001", "command": []string{"rm"}},
	} {
		if got := session.read("preview_verification", args, new(project.VerificationPreview)); !strings.Contains(got, problem) {
			t.Fatalf("expected %q, got %q", problem, got)
		}
	}
	if output := p.ok("requests", "--all"); output != "Requests: 0\n" || len(p.evidence()) != 0 {
		t.Fatalf("a preview left records:\n%s", output)
	}
}

// TestVerificationRequestGroups binds an approval to the exact group and
// returns the outcome of each check.
func TestVerificationRequestGroups(t *testing.T) {
	p := newGroupedRequestProject(t, groupedGo)
	session := p.connect()
	members := []string{"example.org/cart::TestAdd", "example.org/cart::TestBuy"}
	args := map[string]any{"requirement": "ORD-001", "profile": "unit", "reason": "Check"}
	grouped := session.request(args)
	args["isolated"] = true
	isolated := session.request(args)
	narrow := session.request(map[string]any{"requirement": "ORD-001", "criterion": "ORD-001-01", "reason": "Check"})
	if len(grouped.Checks) != 3 || grouped.ID == isolated.ID || !isolated.Isolated || len(narrow.Checks) != 1 {
		t.Fatalf("unexpected requests: %+v %+v %+v", grouped, isolated, narrow)
	}
	for i, check := range grouped.Checks {
		if !slices.Equal(check.Group, members) || len(isolated.Checks[i].Group) != 0 || len(narrow.Checks[0].Group) != 0 {
			t.Fatalf("unexpected groups: %+v and %+v", check, isolated.Checks[i])
		}
	}
	review := p.ok("requests", "--id", grouped.ID)
	if strings.Count(review, "Group: ") != 3 || !strings.Contains(review, "^(TestAdd|TestBuy)$") {
		t.Fatalf("the review hides the group:\n%s", review)
	}
	if review := p.ok("requests", "--id", isolated.ID); strings.Contains(review, "Group: ") || !strings.Contains(review, "Isolated: ") {
		t.Fatalf("unexpected isolated review:\n%s", review)
	}

	// The approval of one selection or launch plan does not cover another.
	approval := p.approval(grouped.ID)
	for _, other := range []string{p.approval(isolated.ID), p.approval(narrow.ID)} {
		p.blocked("approval does not match", "requests", "--id", grouped.ID, "--approve", other)
	}
	p.blocked("approval does not match", "requests", "--id", isolated.ID, "--approve", approval)

	// A launch records its whole group even if the request stops before
	// reporting it, and the request keeps each outcome.
	prepared, err := project.PrepareRequest(t.Context(), p.root, isolated.ID)
	if err != nil {
		t.Fatal(err)
	}
	stop := func(project.VerificationPlan, project.VerificationResult) error { return errors.New("output closed") }
	stopped, _, err := prepared.Execute(t.Context(), prepared.Approval(), stop)
	if err == nil || stopped.Checks[0].Result != "PASSED" || stopped.Checks[1].Result != "" || stopped.Checks[2].Result != "PASSED" {
		t.Fatalf("unexpected interrupted run: %v %+v", err, stopped)
	}
	if len(p.evidence()) != 2 {
		t.Fatalf("unexpected evidence: %+v", p.evidence())
	}

	output := p.ok("requests", "--id", grouped.ID, "--approve", approval)
	if !strings.Contains(output, "Ran 1 distinct check command for 3 checks") {
		t.Fatalf("the approved group was not launched once:\n%s", output)
	}
	done, problem := session.call("get_request", map[string]any{"id": grouped.ID})
	if problem != "" || done.State != project.RequestCompleted {
		t.Fatalf("unexpected outcome: %s %+v", problem, done)
	}
	seen := map[int64]bool{}
	for _, check := range done.Checks {
		if check.Result != "PASSED" || check.EvidenceID == 0 || seen[check.EvidenceID] || !slices.Equal(check.Group, members) {
			t.Fatalf("unexpected check: %+v", done.Checks)
		}
		seen[check.EvidenceID] = true
	}

	// A change of the mapped tests or the profile needs a new request, even for
	// an approval that was already reviewed.
	approval = p.approval(narrow.ID)
	p.write("mapping.yaml", strings.Replace(readFile(t, filepath.Join(p.root, "mapping.yaml")), `["example.org/cart::TestAdd"]`, `["example.org/cart::TestAdd", "example.org/cart::TestSell"]`, 1))
	p.blocked("clean", "requests", "--id", narrow.ID, "--approve", approval)
	p.commit("Extend the mapping")
	p.blocked("stale", "requests", "--id", narrow.ID, "--approve", approval)
	fresh := session.request(map[string]any{"requirement": "ORD-001", "criterion": "ORD-001-01", "reason": "Check"})
	if fresh.ID == narrow.ID || len(fresh.Checks) != 2 {
		t.Fatalf("unexpected new request: %+v", fresh)
	}
	p.blocked("approval does not match", "requests", "--id", fresh.ID, "--approve", approval)

	// A failure in the shared launch leaves the result of the other checks alone.
	p.write("cart_test.go", "package cart\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {}\nfunc TestBuy(t *testing.T) { t.Fatal(\"broken\") }\nfunc TestSell(t *testing.T) { t.Skip(\"later\") }\n")
	p.commit("Break one test")
	mixed := session.request(map[string]any{"requirement": "ORD-001", "reason": "Check"})
	p.blocked("2 of 4 requested checks did not pass", "requests", "--id", mixed.ID, "--approve", p.approval(mixed.ID))
	done, problem = session.call("get_request", map[string]any{"id": mixed.ID})
	want := map[string]string{"example.org/cart::TestAdd": "PASSED", "example.org/cart::TestBuy": "FAILED", "example.org/cart::TestSell": "SKIPPED"}
	if problem != "" || len(done.Checks) != 4 {
		t.Fatalf("unexpected mixed outcome: %s %+v", problem, done)
	}
	for _, check := range done.Checks {
		if check.Result != want[check.Selector] || len(check.Group) != 3 {
			t.Fatalf("unexpected mixed check: %+v", check)
		}
	}
}

// TestVerificationRequestRunnerGroups shows an agent the same pytest and JUnit
// XML groups that the person reviews.
func TestVerificationRequestRunnerGroups(t *testing.T) {
	p := newRequestProject(t, allowRequests)
	executable := filepath.ToSlash(p.executable)
	p.configure(allowRequests + fmt.Sprintf(`
[reusable_profiles.py]
command = [%[1]q]
result_format = "pytest"
match_prefix = "tests/"
timeout_seconds = 30
group_by_file = true

[reusable_profiles.xml]
command = [%[1]q, "{report_dir}"]
result_format = "junit-xml"
match_prefix = "cart::"
timeout_seconds = 30
group_by_command = true
`, executable))
	python := []string{"tests/test_cart.py::test_add", "tests/test_cart.py::test_buy"}
	junit := []string{"cart::adds", "cart::pays"}
	p.write("mapping.yaml", fmt.Sprintf("requirements:\n  - id: ORD-001\n    criteria:\n      - id: ORD-001-01\n        tests: [%q, %q]\n      - id: ORD-001-02\n        tests: [%q, %q, tests/test_other.py::test_sell]\n",
		python[0], junit[0], python[1], junit[1]))
	p.commit("Map runners")
	session := p.connect()
	args := map[string]any{"requirement": "ORD-001"}
	preview := session.preview(args)
	args["reason"] = "Check"
	request := session.request(args)
	var review struct{ Checks []previewCheck }
	if err := json.Unmarshal([]byte(p.ok("requests", "--id", request.ID, "--format", "json")), &review); err != nil {
		t.Fatal(err)
	}
	if len(preview.Checks) != 5 || len(review.Checks) != 5 {
		t.Fatalf("unexpected selection: %+v %+v", preview, review)
	}
	for i, check := range preview.Checks {
		var want []string
		if slices.Contains(python, check.Selector) {
			want = python
		} else if slices.Contains(junit, check.Selector) {
			want = junit
		}
		if !slices.Equal(check.Group, want) || !slices.Equal(review.Checks[i].Group, want) || review.Checks[i].Selector != check.Selector {
			t.Fatalf("the preview and the review differ: %+v %+v", check, review.Checks[i])
		}
	}
}

// TestMappingProposalAmbiguity warns the reviewer about a link that several
// reusable groups would run.
func TestMappingProposalAmbiguity(t *testing.T) {
	settings := "allow_mapping_proposals = true\n" + groupedGo + strings.Replace(selectorGo, ".unit]", ".other]", 1)
	p := newGroupedRequestProject(t, settings)
	proposal, problem := p.connect().call("propose_mapping", map[string]any{"requirement": "ORD-001", "criterion": "ORD-001-02", "tests": []string{"example.org/cart::TestSell"}, "reason": "Covers it"})
	if problem != "" {
		t.Fatal(problem)
	}
	if review := p.ok("requests", "--id", proposal.ID); !strings.Contains(review, `Note: this link would block verification: ambiguous selector "example.org/cart::TestSell" matches other, unit`) {
		t.Fatalf("the review hides the ambiguity:\n%s", review)
	}
}

// TestAgentRequestWorkflow installs the skill where each agent reads it and
// follows its request workflow as that MCP client.
func TestAgentRequestWorkflow(t *testing.T) {
	p := newGroupedRequestProject(t, groupedGo)
	rows := regexp.MustCompile("(?m)^\\| `([a-z_]+)` \\| ([^|]*) \\|")
	names := regexp.MustCompile("`([a-z_]+)`")
	for agent, dir := range map[string]string{"codex": ".agents", "claude-code": ".claude", "opencode": ".agents"} {
		t.Run(agent, func(t *testing.T) {
			p := requestProject{t, p.root, p.executable}
			p.ok("integrate", "--agent", agent)
			guide, err := os.ReadFile(filepath.Join(p.root, dir, "skills", "veritrellis", "references", "mcp.md"))
			if err != nil {
				t.Fatal(err)
			}
			p.git("add", ".")
			p.git("commit", "-qm", "Integrate "+agent, "--allow-empty")
			session := p.connectAs(agent)

			// The installed guide names every tool with all its inputs.
			documented := map[string][]string{}
			for _, row := range rows.FindAllStringSubmatch(string(guide), -1) {
				for _, input := range names.FindAllStringSubmatch(row[2], -1) {
					documented[row[1]] = append(documented[row[1]], input[1])
				}
			}
			for name, tool := range session.tools() {
				if !strings.Contains(string(guide), "`"+name+"`") {
					t.Fatalf("the guide omits %s", name)
				}
				properties, _ := tool.InputSchema.(map[string]any)["properties"].(map[string]any)
				for input := range properties {
					if !slices.Contains(documented[name], input) {
						t.Fatalf("the guide omits input %s of %s: %v", input, name, documented[name])
					}
				}
			}

			selection := map[string]any{"requirement": "ORD-001", "profile": "unit"}
			preview := session.preview(selection)
			if len(preview.Checks) != 3 || len(preview.Blocked) != 0 {
				t.Fatalf("unexpected preview: %+v", preview)
			}
			selection["reason"] = "Check as " + agent
			request := session.request(selection)
			if request.Client != agent || !slices.EqualFunc(request.Checks, preview.Checks, func(a, b project.RequestedCheck) bool {
				return a.Operation == b.Operation && slices.Equal(a.Group, b.Group)
			}) {
				t.Fatalf("the request differs from its preview: %+v", request)
			}
			p.ok("requests", "--id", request.ID, "--approve", p.approval(request.ID))
			done, problem := session.call("get_request", map[string]any{"id": request.ID})
			if problem != "" || done.State != project.RequestCompleted || slices.ContainsFunc(done.Checks, func(c project.RequestedCheck) bool { return c.Result != "PASSED" || c.EvidenceID == 0 }) {
				t.Fatalf("unexpected outcome: %s %+v", problem, done)
			}
		})
	}
}
