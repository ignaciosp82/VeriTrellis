package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"veritrellis/internal/project"
)

type impactFixture struct {
	t    *testing.T
	root string
}

// newImpactFixture copies examples/impact-graph into a Git repository, imports it on a
// baseline commit and changes the shared money module plus the explicitly linked discount module.
func newImpactFixture(t *testing.T, graph bool) impactFixture {
	t.Helper()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	fixture := impactFixture{t: t, root: t.TempDir()}
	example := filepath.Join("..", "..", "examples", "impact-graph")
	err = filepath.WalkDir(example, func(file string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		relative, err := filepath.Rel(example, file)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		fixture.write(filepath.ToSlash(relative), string(data))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	impact := ""
	if graph {
		impact = "[impact]\ngraph = \"dependencies.json\"\n"
	}
	config := "[paths]\nmappings = [\"test-mappings.yaml\"]\n\n" + impact + "\n[security]\nexecution_mode = \"local\"\nallow_network = true\n"
	for _, name := range []string{"discount-rounding", "cart-total", "receipt-total", "catalog-prices"} {
		config += fmt.Sprintf("\n[profiles.%s]\nselector = %q\ncommand = [%q, \"-test.run=^TestVerificationSubprocess$\", \"--\", \"pass\"]\ntimeout_seconds = 10\n",
			name, name, filepath.ToSlash(executable))
	}
	fixture.write("veritrellis.toml", config)
	fixture.write(".gitignore", ".veritrellis/\n")
	fixture.git("init", "--quiet")
	fixture.git("config", "--local", "core.autocrlf", "false")
	fixture.commit("Baseline")
	fixture.ok("init")
	fixture.ok("requirements", "import", "--apply")
	fixture.write("src/money.mjs", "export const round = (amount) => Number(amount.toFixed(2));\n")
	fixture.write("src/discount.mjs", readFile(t, filepath.Join(fixture.root, "src", "discount.mjs"))+"// reviewed\n")
	fixture.write("src/log.mjs", readFile(t, filepath.Join(fixture.root, "src", "log.mjs"))+"// reviewed\n")
	fixture.write("notes.txt", "release notes\n")
	fixture.commit("Change the shared money module")
	return fixture
}

func (f impactFixture) write(name, content string) {
	f.t.Helper()
	file := filepath.Join(f.root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
		f.t.Fatal(err)
	}
}

func (f impactFixture) git(args ...string) string {
	f.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = f.root
	data, err := cmd.CombinedOutput()
	if err != nil {
		f.t.Fatalf("git %v: %v\n%s", args, err, data)
	}
	return strings.TrimSpace(string(data))
}

func (f impactFixture) commit(message string) {
	f.t.Helper()
	f.git("add", "-A")
	f.git("-c", "user.name=VeriTrellis", "-c", "user.email=vt@example.test", "-c", "commit.gpgsign=false", "commit", "-qm", message)
}

func (f impactFixture) vt(args ...string) (string, error) {
	f.t.Helper()
	var output bytes.Buffer
	err := run(context.Background(), args, func() (string, error) { return f.root, nil }, &output)
	return output.String(), err
}

func (f impactFixture) ok(args ...string) string {
	f.t.Helper()
	output, err := f.vt(args...)
	if err != nil {
		f.t.Fatalf("vt %v: %v\n%s", args, err, output)
	}
	return output
}

type impactPreview struct {
	Approval string         `json:"approval"`
	Checks   []previewCheck `json:"checks"`
}

func (f impactFixture) preview(args ...string) impactPreview {
	f.t.Helper()
	var preview impactPreview
	payload := f.ok(append(args, "--dry-run", "--format", "json")...)
	if err := json.Unmarshal([]byte(payload), &preview); err != nil {
		f.t.Fatalf("invalid preview: %v\n%s", err, payload)
	}
	return preview
}

func checkKeys(checks []previewCheck) []string {
	var keys []string
	for _, check := range checks {
		keys = append(keys, check.Criterion+"/"+check.Impact)
	}
	slices.Sort(keys)
	return keys
}

func TestIndirectImpact(t *testing.T) {
	fixture := newImpactFixture(t, true)

	// REG-003-01: each reached criterion once, with its origin and shortest path, through a cycle.
	var diff project.RevisionDiff
	diffJSON := fixture.ok("diff", "--format", "json")
	if err := json.Unmarshal([]byte(diffJSON), &diff); err != nil {
		t.Fatalf("invalid diff: %v\n%s", err, diffJSON)
	}
	inferred := map[string][]string{}
	for _, item := range diff.Inferred {
		if _, seen := inferred[item.Criterion]; seen || item.Origin != "src/money.mjs" || item.Path[0] != item.Origin {
			t.Fatalf("unexpected inferred entry: %+v", item)
		}
		inferred[item.Criterion] = item.Path
	}
	if len(inferred) != 2 ||
		!slices.Equal(inferred["STO-002-01"], []string{"src/money.mjs", "money", "cart", "src/cart.mjs"}) ||
		!slices.Equal(inferred["STO-003-01"], []string{"src/money.mjs", "money", "cart", "checkout", "src/checkout.mjs"}) {
		t.Fatalf("unexpected inferred candidates: %v\n%s", inferred, diffJSON)
	}
	if !slices.Equal(diff.Affected, []string{"STO-001"}) || diff.ImpactGraph != "dependencies.json" || len(diff.GraphRevisions) != 2 {
		t.Fatalf("explicit candidates must stay distinct: %+v", diff)
	}
	for _, check := range diff.Checks {
		want := map[string]string{"STO-001-01": "explicit", "STO-002-01": "inferred", "STO-003-01": "inferred", "STO-004-01": ""}[check.Criterion]
		if check.Impact != want || (check.Impact == "inferred") != (check.ImpactPath != nil) {
			t.Fatalf("unexpected impact for %s: %+v", check.Criterion, check)
		}
	}

	// REG-003-02: missing graph data stays unknown with its reason.
	if !slices.Equal(diff.Unknown, []string{"notes.txt", "src/log.mjs"}) ||
		diff.UnknownReasons["notes.txt"] != project.UnknownNotInGraph ||
		diff.UnknownReasons["src/log.mjs"] != project.UnknownNoLinkedDependents {
		t.Fatalf("unexpected unknown impact: %v %v", diff.Unknown, diff.UnknownReasons)
	}
	text := fixture.ok("diff")
	for _, line := range []string{
		"Unknown impact: notes.txt (not in graph)",
		"Unknown impact: src/log.mjs (no linked dependents)",
		"Inferred: STO-003 / STO-003-01 via src/money.mjs (money) used by cart, used by checkout (src/checkout.mjs)",
	} {
		if !strings.Contains(text, line) {
			t.Fatalf("missing %q in:\n%s", line, text)
		}
	}
	markdown := fixture.ok("report", "--format", "markdown")
	if !strings.Contains(markdown, "- Inferred: STO-002 / STO-002-01 via src/money.mjs (money) used by cart (src/cart.mjs)") ||
		!strings.Contains(markdown, "- Unknown impact: notes.txt (not in graph)") {
		t.Fatalf("report lacks inferred impact:\n%s", markdown)
	}
	if html := fixture.ok("report", "--format", "html"); !strings.Contains(html, "Inferred: STO-003 / STO-003-01") {
		t.Fatal("HTML report lacks inferred impact")
	}

	// REG-003-03: explicit and inferred checks in one approved batch, compared with a full run.
	changed := fixture.preview("verify", "--changed")
	if !slices.Equal(checkKeys(changed.Checks), []string{"STO-001-01/explicit", "STO-002-01/inferred", "STO-003-01/inferred"}) {
		t.Fatalf("unexpected changed selection: %v", checkKeys(changed.Checks))
	}
	for _, check := range changed.Checks {
		if check.Impact == "inferred" && (len(check.ImpactPath) < 4 || check.ImpactPath[0] != "src/money.mjs") {
			t.Fatalf("inferred check without its path: %+v", check)
		}
	}
	full := fixture.preview("verify", "--all")
	var all, omitted []string
	for _, check := range full.Checks {
		all = append(all, check.Criterion)
		if !slices.ContainsFunc(changed.Checks, func(c previewCheck) bool { return c.Criterion == check.Criterion }) {
			omitted = append(omitted, check.Criterion)
		}
	}
	if len(all) != 4 || !slices.Equal(omitted, []string{"STO-004-01"}) {
		t.Fatalf("selection is not the expected subset of the full run: all %v, omitted %v", all, omitted)
	}
	summary := fixture.ok("verify", "--changed", "--dry-run")
	if !strings.Contains(summary, "Selected 3 of 4 runnable checks: 1 explicit, 2 inferred; 2 files with unknown impact.") ||
		!strings.Contains(summary, "[receipt-total] (inferred via src/money.mjs (money) used by cart, used by checkout (src/checkout.mjs))") {
		t.Fatalf("unexpected text preview:\n%s", summary)
	}
	explicit := fixture.preview("verify", "--changed", "--explicit-only")
	if !slices.Equal(checkKeys(explicit.Checks), []string{"STO-001-01/explicit"}) || explicit.Approval == changed.Approval {
		t.Fatalf("--explicit-only must drop inferred checks: %v", checkKeys(explicit.Checks))
	}
	if output, err := fixture.vt("verify", "--changed", "--approve", explicit.Approval); err == nil {
		t.Fatalf("an explicit-only digest must not approve the full changed batch:\n%s", output)
	}
	executed := fixture.ok("verify", "--changed", "--approve", changed.Approval)
	for _, criterion := range []string{"STO-001-01", "STO-002-01", "STO-003-01"} {
		if !strings.Contains(executed, "Result: PASSED "+criterion[:7]+" / "+criterion) {
			t.Fatalf("missing result for %s:\n%s", criterion, executed)
		}
	}
	if strings.Contains(executed, "Result: PASSED STO-004") {
		t.Fatalf("unrelated check executed:\n%s", executed)
	}
	if _, err := fixture.vt("verify", "--all", "--explicit-only", "--dry-run"); err == nil {
		t.Fatal("--explicit-only must require --changed")
	}

	// MCP-002-01: inferred candidates over MCP, explicit list unchanged, database untouched.
	checkImpactMCP(t, fixture.root)

	// REG-003-04: an invalid graph fails without selecting checks.
	fixture.write("dependencies.json", `{"version": 1, "modules": {"cart": {"paths": ["src/cart.mjs"], "depends_on": ["pricing"]}}}`)
	fixture.commit("Break the graph")
	output, err := fixture.vt("verify", "--changed", "--dry-run")
	if err == nil || !strings.Contains(err.Error(), `depends on missing module "pricing"`) || strings.Contains(output, "Selected") {
		t.Fatalf("invalid graph accepted: %v\n%s", err, output)
	}
	// Reports, gates and badges do not use the graph, so a broken graph is recorded, not fatal.
	markdown = fixture.ok("report", "--format", "markdown", "--base", "HEAD~1")
	if !strings.Contains(markdown, `- Dependency graph not used: impact.graph "dependencies.json" at`) ||
		!strings.Contains(markdown, "- Unknown impact: dependencies.json\n") {
		t.Fatalf("report should record the graph problem and keep explicit impact:\n%s", markdown)
	}
	// REG-003-06: explicit-only selection does not need the graph, so a broken graph does not block it.
	output = fixture.ok("verify", "--changed", "--explicit-only", "--dry-run")
	if !strings.Contains(output, "Dependency graph not used: impact.graph") {
		t.Fatalf("explicit-only selection should note the unused graph:\n%s", output)
	}

	// REG-003-07: the commit that repairs the graph compares with a parent whose graph is invalid.
	fixture.write("dependencies.json", fixture.git("show", "HEAD~1:dependencies.json")+"\n")
	fixture.commit("Repair the graph")
	output = fixture.ok("diff")
	if !strings.Contains(output, `Dependency graph warning: impact.graph "dependencies.json" at`) || !strings.Contains(output, "; ignored") {
		t.Fatalf("diff should warn about the ignored base graph:\n%s", output)
	}
	// The Markdown and HTML reports carry the same warning.
	for _, format := range []string{"markdown", "html"} {
		report := fixture.ok("report", "--format", format, "--base", "HEAD~1")
		if !strings.Contains(report, "Dependency graph warning: impact.graph") {
			t.Fatalf("%s report should warn about the ignored base graph:\n%s", format, report)
		}
	}
	fixture.ok("verify", "--changed", "--dry-run")
}

func checkImpactMCP(t *testing.T, root string) {
	t.Helper()
	database := filepath.Join(root, ".veritrellis", "state.db")
	before := readFile(t, database)
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	client := mcp.NewClient(&mcp.Implementation{Name: "vt-impact-test", Version: "1"}, nil)
	command := exec.Command(executable, "-test.run=^TestMCPServerSubprocess$", "--", root)
	command.Dir = filepath.Dir(root)
	session, err := client.Connect(ctx, &mcp.CommandTransport{Command: command}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "get_affected_requirements",
		Arguments: map[string]any{"paths": []string{"src/money.mjs", "src/discount.mjs", "notes.txt"}}})
	if err != nil || result.IsError {
		t.Fatalf("get_affected_requirements: %v %+v", err, result)
	}
	data, err := json.Marshal(result.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	var impact project.PathImpact
	if err := json.Unmarshal(data, &impact); err != nil {
		t.Fatal(err)
	}
	var criteria []string
	for _, item := range impact.Inferred {
		criteria = append(criteria, item.Criterion)
		if item.Origin != "src/money.mjs" || len(item.Path) < 4 {
			t.Fatalf("inferred entry without explanation: %+v", item)
		}
	}
	if !slices.Equal(impact.Requirements, []string{"STO-001"}) || !slices.Equal(criteria, []string{"STO-002-01", "STO-003-01"}) ||
		!slices.Equal(impact.Unknown, []string{"notes.txt"}) || impact.UnknownReasons["notes.txt"] != project.UnknownNotInGraph {
		t.Fatalf("unexpected MCP impact: %s", data)
	}
	if readFile(t, database) != before {
		t.Fatal("MCP impact query changed the database")
	}
}

// REG-003-05: without impact.graph the selection and output stay explicit.
func TestIndirectImpactWithoutGraph(t *testing.T) {
	fixture := newImpactFixture(t, false)
	diffJSON := fixture.ok("diff", "--format", "json")
	for _, key := range []string{`"inferred"`, `"unknown_reasons"`, `"impact_graph"`, `"impact"`} {
		if strings.Contains(diffJSON, key) {
			t.Fatalf("graph field %s without a graph:\n%s", key, diffJSON)
		}
	}
	var diff project.RevisionDiff
	if err := json.Unmarshal([]byte(diffJSON), &diff); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(diff.Unknown, []string{"notes.txt", "src/log.mjs", "src/money.mjs"}) || !slices.Equal(diff.Affected, []string{"STO-001"}) {
		t.Fatalf("unexpected explicit impact: %+v", diff)
	}
	changed := fixture.preview("verify", "--changed")
	if len(changed.Checks) != 1 || changed.Checks[0].Criterion != "STO-001-01" || changed.Checks[0].Impact != "" {
		t.Fatalf("unexpected selection without a graph: %+v", changed.Checks)
	}
	if explicit := fixture.preview("verify", "--changed", "--explicit-only"); explicit.Approval != changed.Approval {
		t.Fatal("--explicit-only must not change the digest without a graph")
	}
	if text := fixture.ok("verify", "--changed", "--dry-run"); !strings.Contains(text, "Selected 1 of 4 runnable checks: 1 explicit, 0 inferred; 3 files with unknown impact.") {
		t.Fatalf("unexpected summary:\n%s", text)
	}
}
