package main

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const selectorGo = `
[reusable_profiles.unit]
command = ["go"]
result_format = "go-test-json"
match_prefix = "example.org/cart::"
timeout_seconds = 30
`

func selectorFixture(t *testing.T, settings, selector string) requestProject {
	t.Helper()
	p := newRequestProject(t, settings)
	p.write("mapping.yaml", fmt.Sprintf("requirements:\n  - id: ORD-001\n    criteria:\n      - id: ORD-001-01\n        files: [cart.go]\n        tests: [%q]\n", selector))
	p.write("cart.go", "package cart\n")
	p.commit("Map selector")
	return p
}

var selectorModes = [][]string{
	{"--requirement", "ORD-001", "--criterion", "ORD-001-01"},
	{"--all"},
	{"--changed"},
}

func selectorPreview(t *testing.T, p requestProject, selection ...string) (previewCheck, string) {
	t.Helper()
	var plan struct {
		Checks   []previewCheck
		Approval string
	}
	output := p.ok(append([]string{"verify", "--dry-run", "--format", "json"}, selection...)...)
	if err := json.Unmarshal([]byte(output), &plan); err != nil || len(plan.Checks) != 1 || plan.Approval == "" {
		t.Fatalf("preview %v: %v %s", selection, err, output)
	}
	return plan.Checks[0], plan.Approval
}

func TestSelectorResolution(t *testing.T) {
	const selector = "example.org/cart::TestAdd"
	p := selectorFixture(t, selectorGo+`
[reusable_profiles.python]
command=["python"]
result_format="pytest"
match_prefix="tests/"
timeout_seconds=30
`, selector)
	for _, selection := range selectorModes {
		check, _ := selectorPreview(t, p, selection...)
		if check.Profile != "unit:"+selector || check.Selector != selector || len(check.Command) != 7 || !slices.Equal(check.Command[1:], []string{"test", "-json", "-count=1", "-run", "^TestAdd$", "example.org/cart"}) {
			t.Fatalf("%v: %+v", selection, check)
		}
		text := p.ok(append([]string{"verify", "--dry-run"}, selection...)...)
		if !strings.Contains(text, "Test: "+selector) || !strings.Contains(text, "unit:"+selector) || !strings.Contains(text, "^TestAdd$") {
			t.Fatal(text)
		}
	}

	const node = "tests/test_cart.py::test_total[one item]"
	p.write("mapping.yaml", fmt.Sprintf("requirements:\n  - id: ORD-001\n    criteria:\n      - id: ORD-001-01\n        tests: [%q, %q]\n", selector, node))
	p.commit("Add pytest selector")
	p.blocked("concrete name", "verify", "--requirement", "ORD-001", "--criterion", "ORD-001-01", "--dry-run")
	py, _ := selectorPreview(t, p, "--requirement", "ORD-001", "--criterion", "ORD-001-01", "--profile", "python")
	if py.Profile != "python:"+node || len(py.Command) != 5 || py.Command[4] != node {
		t.Fatalf("expected one literal node argument: %+v", py)
	}

	// Use the report fixture to check execution, exact failure attribution and history.
	p.configure(fmt.Sprintf(`
[reusable_profiles.xml]
command=[%q,"-test.run=^TestJUnitReportSubprocess$","--","failure","{report_dir}"]
result_format="junit-xml"
match_prefix="demo::"
timeout_seconds=30
`, filepath.ToSlash(p.executable)))
	p.write("mapping.yaml", "requirements:\n  - id: ORD-001\n    criteria:\n      - id: ORD-001-01\n        tests: [demo::asserts]\n")
	p.commit("Map JUnit case")
	check, approval := selectorPreview(t, p, "--all")
	if check.Profile != "xml:demo::asserts" {
		t.Fatal(check)
	}
	output, err := p.vt("verify", "--all", "--approve", approval)
	if err == nil || !strings.Contains(output, "FAILED (failure)") || !strings.Contains(p.ok("history", "ORD-001"), check.Profile) || !strings.Contains(p.ok("status"), "FAILED") {
		t.Fatalf("missing evidence: %v %s", err, output)
	}
}

func TestSelectorAmbiguity(t *testing.T) {
	settings := selectorGo + strings.Replace(selectorGo, ".unit]", ".other]", 1)
	const selector = "example.org/cart::TestAdd"
	p := selectorFixture(t, settings, selector)
	for _, selection := range selectorModes {
		output, err := p.vt(append([]string{"verify", "--dry-run"}, selection...)...)
		if err == nil || !strings.Contains(output+err.Error(), "other, unit") || !strings.Contains(output+err.Error(), "--profile") || strings.Contains(output, "Approval:") {
			t.Fatalf("%v: %s %v", selection, output, err)
		}
	}
	for _, choice := range []string{"unit", "unit:" + selector} {
		check, _ := selectorPreview(t, p, "--requirement", "ORD-001", "--criterion", "ORD-001-01", "--profile", choice)
		if check.Profile != "unit:"+selector {
			t.Fatal(check)
		}
	}
	p.write("unrelated.txt", "unchanged selection")
	p.commit("Unrelated")
	if output := p.ok("verify", "--changed", "--dry-run"); strings.Contains(output, "Approval:") {
		t.Fatal(output)
	}
	p.configure(settings + `
[reusable_profiles.unit.checks]
chosen={selector="example.org/cart::TestAdd",timeout_seconds=45}
`)
	p.write("cart.go", "package cart\n// updated\n")
	p.commit("Choose one")
	for _, selection := range selectorModes {
		check, _ := selectorPreview(t, p, selection...)
		if check.Profile != "chosen" || check.TimeoutSeconds != 45 {
			t.Fatal(check)
		}
	}
}

func TestSelectorDiagnostics(t *testing.T) {
	p := selectorFixture(t, selectorGo, "example.org/cart::TestAdd|.*")
	for _, selection := range selectorModes {
		output, err := p.vt(append([]string{"verify", "--dry-run"}, selection...)...)
		if err == nil || !strings.Contains(output+err.Error(), "invalid selector") || !strings.Contains(output+err.Error(), "unit") || strings.Contains(output, "Approval:") {
			t.Fatalf("%v: %s %v", selection, output, err)
		}
	}
	p = selectorFixture(t, selectorGo, "missing::test")
	p.blocked("unsupported selector", "verify", "--dry-run", "--requirement", "ORD-001", "--criterion", "ORD-001-01")
	for _, mode := range []string{"--all", "--changed"} {
		output := p.ok("verify", mode, "--dry-run")
		if !strings.Contains(output, "unsupported selector") || !strings.Contains(output, "match_prefix") || strings.Contains(output, "Approval:") {
			t.Fatal(output)
		}
	}
}

// A test that a reusable scope covers needs only a mapping, so proposals and
// suggestions must not ask for another profile.
func TestSelectorScopesInProposals(t *testing.T) {
	const covered, other = "tests/unit/test_orders.py::test_unmapped", "tests/other/test_orders.py::test_unmapped"
	p := newRequestProject(t, `
[mcp]
allow_mapping_proposals = true

[reusable_profiles.python]
command = ["python"]
result_format = "pytest"
match_prefix = "tests/unit/"
timeout_seconds = 30
`)
	p.write("tests/unit/test_orders.py", "def test_unmapped():\n    pass\n")
	p.write("tests/other/test_orders.py", "def test_unmapped():\n    pass\n")
	p.commit("Add tests")
	if out := p.ok("suggest"); !strings.Contains(out, covered+" (profile python:"+covered+")") || !strings.Contains(out, other+" (no profile)") {
		t.Errorf("suggestions: %s", out)
	}
	request, problem := p.connect().call("propose_mapping", map[string]any{"requirement": "ORD-001", "criterion": "ORD-001-03", "tests": []string{covered, other}, "reason": "Covers it"})
	if problem != "" {
		t.Fatal(problem)
	}
	if out := p.ok("requests", "--id", request.ID); strings.Contains(out, fmt.Sprintf("no profile runs %q", covered)) || !strings.Contains(out, fmt.Sprintf("no profile runs %q", other)) {
		t.Errorf("proposal: %s", out)
	}
}
