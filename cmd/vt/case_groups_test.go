package main

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

// TestCaseGroupEvidence verifies pytest nodes and JUnit cases in shared
// processes and records each mapping on its own.
func TestCaseGroupEvidence(t *testing.T) {
	if err := exec.Command("python", "-B", "-m", "pytest", "--version").Run(); err != nil {
		t.Skip("pytest is unavailable")
	}
	settings := func(timeout int) string {
		return fmt.Sprintf(`
[reusable_profiles.py]
command = ["python"]
result_format = "pytest"
match_prefix = "tests/"
timeout_seconds = %d
group_by_file = true

[reusable_profiles.xml]
command = ["python", "-B", "write_report.py", "{report_dir}"]
result_format = "junit-xml"
match_prefix = "cart::"
timeout_seconds = %d
group_by_command = true
`, timeout, timeout)
	}
	p := newRequestProject(t, settings(30))
	tests := []string{"tests/test_cart.py::test_view[full view]", "tests/test_cart.py::test_view[other]", "tests/test_cart.py::test_setup",
		"cart::adds", "cart::pays", "cart::absent", "tests/test_cart.py::test_view[full view]"}
	spec := "## Requirements\n\n### Requirement: ORD-001 Orders\n"
	mapping := "requirements:\n  - id: ORD-001\n    criteria:\n"
	for i, test := range tests {
		spec += fmt.Sprintf("\n#### Scenario: ORD-001-%02d Case %d\n", i+1, i+1)
		mapping += fmt.Sprintf("      - id: ORD-001-%02d\n        tests: [%q]\n", i+1, test)
	}
	p.write("openspec/specs/orders/spec.md", spec)
	p.write("mapping.yaml", mapping)
	p.write("tests/test_cart.py", `import pytest
@pytest.mark.parametrize("view", ["full view", "other"])
def test_view(view):
    assert view == "full view"
@pytest.fixture
def broken():
    raise RuntimeError("fixture")
def test_setup(broken):
    pass
`)
	report := `import sys
from pathlib import Path
Path(sys.argv[1], "cart.xml").write_text("<testsuite><testcase classname='cart' name='adds'/><testcase classname='cart' name='pays'><error/></testcase></testsuite>")
sys.exit(1)
`
	p.write("write_report.py", report)
	p.commit("Grouped cases")
	p.ok("requirements", "import", "--apply")

	var batch struct {
		Checks   []previewCheck
		Approval string
	}
	if err := json.Unmarshal([]byte(p.ok("verify", "--all", "--dry-run", "--format", "json")), &batch); err != nil || len(batch.Checks) != len(tests) {
		t.Fatalf("preview: %v %+v", err, batch)
	}
	for _, check := range batch.Checks {
		if len(check.Group) != 3 || !slices.Contains(check.Group, check.Selector) {
			t.Fatalf("group of %s: %q", check.Selector, check.Group)
		}
	}
	if text := p.ok("verify", "--all", "--dry-run", "--isolated"); strings.Contains(text, "Group:") {
		t.Fatal(text)
	}
	// verify runs the current batch and returns its results in mapping order.
	verify := func(launches int) string {
		t.Helper()
		out, err := p.vt("verify", "--all", "--approve", approveAll(t, p))
		if err == nil || !strings.Contains(out, fmt.Sprintf("Ran %d distinct check commands for 7 checks", launches)) {
			t.Fatalf("%v %s", err, out)
		}
		var results []string
		for line := range strings.Lines(out) {
			if result, ok := strings.CutPrefix(line, "Result: "); ok {
				result, _, _ = strings.Cut(result, " ORD-001 ")
				results = append(results, result)
			}
		}
		return strings.Join(results, ", ")
	}
	if got := verify(2); got != "PASSED, FAILED, ERROR, PASSED, FAILED (error), ERROR, PASSED" {
		t.Fatal(got)
	}
	evidence := p.evidence()
	if len(evidence) != len(tests) || evidence[4].FailureKind != "error" || evidence[3].Selector != "cart::adds" {
		t.Fatalf("evidence %+v", evidence)
	}
	if history := p.ok("history", "ORD-001"); !strings.Contains(history, "cart::absent") || !strings.Contains(history, "tests/test_cart.py::test_view[other]") {
		t.Fatal(history)
	}

	p.write("write_report.py", "import sys\nsys.exit(1)\n")
	p.commit("Stop writing the report")
	if got := verify(2); got != "PASSED, FAILED, ERROR, ERROR, ERROR, ERROR, PASSED" {
		t.Fatal(got)
	}

	p.configure(settings(2))
	p.write("write_report.py", report[:strings.Index(report, "sys.exit")]+"sys.stdout.flush()\nimport time\ntime.sleep(30)\n")
	p.write("tests/test_cart.py", "import time\ntime.sleep(30)\n")
	p.commit("Never finish")
	if got := verify(2); got != strings.TrimSuffix(strings.Repeat("TIMEOUT, ", 7), ", ") {
		t.Fatal(got)
	}
}
