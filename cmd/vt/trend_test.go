package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"veritrellis/internal/project"
)

func TestVerificationTrend(t *testing.T) {
	root := t.TempDir()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	write := func(name, contents string) {
		t.Helper()
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, output)
		}
		return strings.TrimSpace(string(output))
	}
	vt := func(args ...string) (string, error) {
		var output bytes.Buffer
		err := run(context.Background(), args, func() (string, error) { return root, nil }, &output)
		return output.String(), err
	}
	ok := func(args ...string) string {
		t.Helper()
		output, err := vt(args...)
		if err != nil {
			t.Fatalf("vt %v: %v\n%s", args, err, output)
		}
		return output
	}
	commit := func(message string) string {
		t.Helper()
		git("add", "openspec", "mapping.yaml", "veritrellis.toml", "behavior.txt", "notes.txt")
		git("-c", "user.name=VeriTrellis", "-c", "user.email=vt@example.test", "-c", "commit.gpgsign=false", "commit", "-qm", message)
		return git("rev-parse", "HEAD")
	}
	verify := func(expected string) {
		t.Helper()
		args := []string{"verify", "--requirement", "REQ-001", "--criterion", "SC-001", "--profile", "example"}
		preview := ok(append(args, "--dry-run")...)
		_, approval, found := strings.Cut(preview, "Approval: ")
		if !found {
			t.Fatal(preview)
		}
		output, err := vt(append(args, "--approve", strings.TrimSpace(approval))...)
		if (err == nil) != (expected == "PASSED") || !strings.Contains(output, "Result: "+expected) {
			t.Fatalf("wanted %s, got %v\n%s", expected, err, output)
		}
	}
	trend := func(args ...string) project.VerificationTrend {
		t.Helper()
		output := ok(append([]string{"history", "--trend", "--format", "json"}, args...)...)
		var result project.VerificationTrend
		if err := json.Unmarshal([]byte(output), &result); err != nil {
			t.Fatalf("%v\n%s", err, output)
		}
		return result
	}

	write("openspec/specs/example/spec.md", "## Requirements\n\n### Requirement: REQ-001 Example\n\n#### Scenario: SC-001 Automated\n")
	write("mapping.yaml", "requirements:\n  - id: REQ-001\n    criteria:\n      - id: SC-001\n        tests: [behavior]\n")
	write("veritrellis.toml", fmt.Sprintf(`
[paths]
mappings = ["mapping.yaml"]

[security]
execution_mode = "local"
allow_network = true

[profiles.example]
selector = "behavior"
command = [%q, "-test.run=^TestVerificationSubprocess$", "--", "from-file"]
timeout_seconds = 10
`, filepath.ToSlash(executable)))
	write("behavior.txt", "pass")
	write("notes.txt", "one")
	git("init", "--quiet")
	git("config", "--local", "core.autocrlf", "false")
	pass := commit("Passing behavior")
	ok("init")
	ok("requirements", "import", "--apply")
	verify("PASSED")

	write("behavior.txt", "fail")
	fail := commit("Introduce regression")
	verify("FAILED")
	verify("FAILED")

	write("behavior.txt", "pass")
	recovered := commit("Recover behavior")
	verify("PASSED")
	verify("PASSED")

	write("notes.txt", "two")
	gap := commit("Unverified change")

	write("behavior.txt", "fail")
	write("openspec/specs/example/spec.md", "## Requirements\n\n### Requirement: REQ-001 Example\n\n#### Scenario: SC-001 Automated\n\n### Requirement: REQ-002 Added later\n\n#### Scenario: SC-201 Pending\n")
	afterGap := commit("Fail after a gap and add a requirement")
	ok("requirements", "import", "--apply")
	verify("FAILED")

	result := trend()
	if result.Head != afterGap || result.Path != "first-parent" || result.Limit != project.DefaultTrendLimit {
		t.Fatalf("unexpected trend header: %+v", result)
	}
	var observed []string
	for _, revision := range result.Revisions {
		observed = append(observed, fmt.Sprintf("%s %s %d/%d failed=%d none=%d gap=%v reg=%v rec=%v add=%v",
			revision.Revision, revision.Scope, revision.Counts["VERIFIED"], revision.Total, revision.Counts["FAILED"],
			revision.Counts["NO_EVIDENCE"], revision.Gap, revision.Regressions, revision.Recoveries, fmt.Sprint(revision.Added)))
	}
	expected := []string{
		pass + " snapshot 1/1 failed=0 none=0 gap=false reg=[] rec=[] add=[]",
		fail + " inherited 0/1 failed=1 none=0 gap=false reg=[REQ-001] rec=[] add=[]",
		recovered + " inherited 1/1 failed=0 none=0 gap=false reg=[] rec=[REQ-001] add=[]",
		gap + " inherited 0/1 failed=0 none=1 gap=true reg=[] rec=[] add=[]",
		afterGap + " snapshot 0/2 failed=1 none=1 gap=false reg=[] rec=[] add=[{REQ-002 }]",
	}
	if !reflect.DeepEqual(observed, expected) {
		t.Fatalf("unexpected trend:\n%s\nwant:\n%s", strings.Join(observed, "\n"), strings.Join(expected, "\n"))
	}
	// Repeated attempts link every revision to the attempts that decided it.
	if attempts := result.Revisions[1].Requirements[0].Automated; len(attempts) != 1 {
		t.Fatalf("retries must collapse into the latest attempt: %v", attempts)
	}

	if limited := trend("--limit", "2"); len(limited.Revisions) != 2 || limited.Revisions[0].Revision != gap || limited.Revisions[0].Scope != project.ScopeCurrent {
		t.Fatalf("unexpected limited trend: %+v", limited)
	}

	// The HTML chart reads the same trend as the JSON output for the same limit.
	page := ok("report", "--format", "html", "--trend", "10")
	_, tail, _ := strings.Cut(page, `<script type="application/json" id="data">`)
	raw, _, _ := strings.Cut(tail, "</script>")
	var data htmlData
	if err := json.Unmarshal([]byte(raw), &data); err != nil || !reflect.DeepEqual(data.Trend, &result) {
		t.Fatalf("HTML trend differs from vt history --trend --format json: %v", err)
	}
	for _, detail := range []string{"<td>1 of 1</td>", "<td>0 of 2</td>", "Regression: REQ-001", "Recovery: REQ-001", "<code>" + gap[:9] + "</code>"} {
		if !strings.Contains(page, detail) {
			t.Fatalf("HTML trend misses %q", detail)
		}
	}
	if strings.Count(page, `class="trend-gap"`) != 2 {
		t.Fatal("the gap revision must be drawn as a gap in both views")
	}

	checkTrendMCP(t, root, executable, map[int]project.VerificationTrend{0: result, 2: trend("--limit", "2")})

	text := ok("history", "--trend")
	for _, detail := range []string{"Verification trend along 5 first-parent revisions", pass[:9] + " 1/1", "regression REQ-001", "recovery REQ-001", "GAP", "+REQ-002", "vt history <id>"} {
		if !strings.Contains(text, detail) {
			t.Fatalf("text trend missing %q:\n%s", detail, text)
		}
	}
	// An inconclusive observation between two failures is neither a recovery nor a regression.
	db, err := sql.Open("sqlite", filepath.Join(root, ".veritrellis", "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, outcome := range []string{"TIMEOUT", "ERROR", "SKIPPED"} {
		if _, err := db.Exec("UPDATE verification_evidence SET result=? WHERE revision=?", outcome, recovered); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec("UPDATE verification_evidence SET result=? WHERE revision=?", outcome, pass); err != nil {
			t.Fatal(err)
		}
		changed := trend()
		for _, i := range []int{0, 2} {
			if changed.Revisions[i].Counts["PARTIALLY_VERIFIED"] != 1 {
				t.Fatalf("%s should leave partial evidence", outcome)
			}
		}
		for _, r := range changed.Revisions {
			if len(r.Regressions)+len(r.Recoveries) != 0 {
				t.Fatalf("%s produced a transition: %+v", outcome, r)
			}
		}
		_, tail, _ := strings.Cut(ok("report", "--format", "html", "--trend", "10"), `<script type="application/json" id="data">`)
		raw, _, _ := strings.Cut(tail, "</script>")
		var pageData htmlData
		if err := json.Unmarshal([]byte(raw), &pageData); err != nil || !reflect.DeepEqual(pageData.Trend, &changed) {
			t.Fatalf("HTML trend mismatch for %s: %v", outcome, err)
		}
		checkTrendMCP(t, root, executable, map[int]project.VerificationTrend{0: changed})
	}
	for _, args := range [][]string{{"history", "--trend", "REQ-001"}, {"history", "--limit", "3", "REQ-001"}, {"history", "--trend", "--limit", "0"}} {
		if _, err := vt(args...); err == nil {
			t.Fatalf("vt %v should fail", args)
		}
	}
}

// checkTrendMCP compares get_verification_trend with the CLI JSON for the same
// limits (0 selects the default) and confirms the tool rejects bad limits and
// leaves the database untouched.
func checkTrendMCP(t *testing.T, root, executable string, expected map[int]project.VerificationTrend) {
	t.Helper()
	database := filepath.Join(root, ".veritrellis", "state.db")
	before := readFile(t, database)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	client := mcp.NewClient(&mcp.Implementation{Name: "vt-trend-test", Version: "1"}, nil)
	command := exec.Command(executable, "-test.run=^TestMCPServerSubprocess$", "--", root)
	command.Dir = filepath.Dir(root)
	session, err := client.Connect(ctx, &mcp.CommandTransport{Command: command}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	for limit, want := range expected {
		args := map[string]any{}
		if limit != 0 {
			args["limit"] = limit
		}
		result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "get_verification_trend", Arguments: args})
		if err != nil || result.IsError || result.StructuredContent == nil {
			t.Fatalf("get_verification_trend %v: %v, %+v", args, err, result)
		}
		data, err := json.Marshal(result.StructuredContent)
		if err != nil {
			t.Fatal(err)
		}
		var got project.VerificationTrend
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("CLI and MCP trend differ for %v:\n%+v\nvs\n%+v", args, want, got)
		}
	}
	// Summary mode keeps every revision field except the per-requirement lists.
	summary, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "get_verification_trend", Arguments: map[string]any{"summary": true}})
	if err != nil || summary.IsError {
		t.Fatalf("get_verification_trend summary: %v, %+v", err, summary)
	}
	data, err := json.Marshal(summary.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	var brief struct {
		project.VerificationTrend
		Summary bool `json:"summary"`
	}
	if err := json.Unmarshal(data, &brief); err != nil || !brief.Summary || strings.Contains(string(data), `"requirements"`) {
		t.Fatalf("summary trend keeps requirement lists: %v\n%s", err, data)
	}
	want := expected[0]
	want.Revisions = slices.Clone(want.Revisions)
	for i := range want.Revisions {
		want.Revisions[i].Requirements = nil
	}
	if !reflect.DeepEqual(brief.VerificationTrend, want) {
		t.Fatalf("summary trend differs from the CLI counts:\n%+v\nvs\n%+v", want, brief.VerificationTrend)
	}
	for _, limit := range []any{0, -1, 101, 2.5, "ten"} {
		result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "get_verification_trend", Arguments: map[string]any{"limit": limit}})
		if err == nil && !result.IsError {
			t.Fatalf("limit %v accepted", limit)
		}
	}
	if after := readFile(t, database); before != after {
		t.Fatal("MCP changed the verification database")
	}
}
