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
	"strconv"
	"strings"
	"testing"

	"veritrellis/internal/project"
)

// TestOSVScannerEvidence runs recorded OSV-Scanner reports through vt verify,
// applies security.minimum_severity, and keeps the findings in reports and
// evidence bundles.
func TestOSVScannerEvidence(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	write := func(root, name, content string) {
		t.Helper()
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	git := func(root string, args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=VeriTrellis", "-c", "user.email=vt@example.test", "-c", "commit.gpgsign=false"}, args...)...)
		cmd.Dir = root
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, output)
		}
		return strings.TrimSpace(string(output))
	}
	vtIn := func(root string, args ...string) (string, error) {
		t.Helper()
		var output bytes.Buffer
		err := run(context.Background(), args, func() (string, error) { return root, nil }, &output)
		return output.String(), err
	}
	okIn := func(root string, args ...string) string {
		t.Helper()
		output, err := vtIn(root, args...)
		if err != nil {
			t.Fatalf("vt %v: %v\n%s", args, err, output)
		}
		return output
	}
	keys := t.TempDir()
	_, public, _ := strings.Cut(okIn(keys, "evidence", "keygen", "--output", "ci.key"), "signer = ")
	private, err := os.ReadFile(filepath.Join(keys, "ci.key"))
	if err != nil {
		t.Fatal(err)
	}

	root := t.TempDir()
	fixtures := filepath.Join("..", "..", "examples", "dependency-scan", "fixtures")
	for _, name := range []string{"osv-compliant.json", "osv-violation.json"} {
		data, err := os.ReadFile(filepath.Join(fixtures, name))
		if err != nil {
			t.Fatal(err)
		}
		write(root, "fixtures/"+name, string(data))
	}
	write(root, "fixtures/go.json", `{"config":{"scanner_name":"govulncheck","scanner_version":"v1.11.0","scan_level":"symbol","scan_mode":"source","db":"https://vuln.go.dev","db_last_modified":"2026-01-02T00:00:00Z"}}
{"SBOM":{"roots":["app/cmd"],"modules":[{"path":"app"},{"path":"lib","version":"v1.0.0"}]}}
{"osv":{"id":"GO-TEST"}}
{"finding":{"osv":"GO-TEST","fixed_version":"v1.1.0","trace":[{"module":"lib","version":"v1.0.0","package":"lib","function":"Parse"},{"package":"app/cmd","function":"main"}]}}`)
	write(root, "openspec/specs/deps/spec.md", "## Requirements\n\n### Requirement: DEP-001 Locked dependencies\n\n"+
		"#### Scenario: DEP-001-01 Fixed release\n\n#### Scenario: DEP-001-02 Affected release\n\n#### Scenario: DEP-001-03 Broken scan\n\n#### Scenario: DEP-001-04 Go module\n")
	write(root, "mapping.yaml", "requirements:\n  - id: DEP-001\n    criteria:\n"+
		"      - id: DEP-001-01\n        tests: [compliant/package-lock.json]\n"+
		"      - id: DEP-001-02\n        tests: [violation/package-lock.json]\n"+
		"      - id: DEP-001-03\n        tests: [broken/package-lock.json]\n      - id: DEP-001-04\n        tests: [app]\n")
	profile := func(name, selector, fixture string, exit int) string {
		return fmt.Sprintf(`
[profiles.%s]
selector = %q
command = [%q, "-test.run=^TestOSVScannerSubprocess$", "--", %q, %q]
result_format = "osv-scanner"
timeout_seconds = 30
`, name, selector, filepath.ToSlash(executable), fixture, strconv.Itoa(exit))
	}
	config := func(severity string) string {
		return fmt.Sprintf(`[project]
name = "deps"
root = "."
id = %q

[paths]
mappings = ["mapping.yaml"]

[security]
execution_mode = "local"
allow_network = true
minimum_severity = %q

[evidence.trust]
match = "portable"

[evidence.trust.keys]
ci = %q
`, portabilityProjectID, severity, strings.Trim(strings.TrimSpace(public), `"`)) +
			profile("compliant", "compliant/package-lock.json", "fixtures/osv-compliant.json", 0) +
			profile("violation", "violation/package-lock.json", "fixtures/osv-violation.json", 1) +
			profile("broken", "broken/package-lock.json", "fixtures/osv-violation.json", 127) +
			strings.Replace(profile("go", "app", "fixtures/go.json", 0), `result_format = "osv-scanner"`, `result_format = "govulncheck"`, 1)
	}
	write(root, "veritrellis.toml", config("high"))
	git(root, "init", "--quiet")
	git(root, "config", "core.autocrlf", "false")
	git(root, "add", ".")
	git(root, "commit", "-qm", "Fixture")
	okIn(root, "init")
	okIn(root, "requirements", "import", "--apply")

	preview := okIn(root, "verify", "--requirement", "DEP-001", "--criterion", "DEP-001-02", "--profile", "violation", "--dry-run")
	if !strings.Contains(preview, "Result format: osv-scanner (fails at high or above)") {
		t.Fatalf("unexpected preview:\n%s", preview)
	}
	var batch struct {
		Approval string `json:"approval"`
		Checks   []struct {
			MinimumSeverity string `json:"minimum_severity"`
		} `json:"checks"`
	}
	if err := json.Unmarshal([]byte(okIn(root, "verify", "--all", "--dry-run", "--format", "json")), &batch); err != nil {
		t.Fatal(err)
	}
	if len(batch.Checks) != 4 || batch.Checks[0].MinimumSeverity != "high" {
		t.Fatalf("unexpected batch preview: %+v", batch)
	}
	output, err := vtIn(root, "verify", "--all", "--approve", batch.Approval)
	if err == nil {
		t.Fatalf("a violation and a broken scan must fail the batch:\n%s", output)
	}
	for _, want := range []string{
		"Result: PASSED DEP-001 / DEP-001-01 [compliant]",
		"  Scan: 1 package, 0 findings, 0 at or above high\n",
		"Result: FAILED DEP-001 / DEP-001-02 [violation]",
		"  Scan: 1 package, 1 finding, 1 at or above high\n    lodash 4.17.20: GHSA-35jh-r3h4-6jhm (high)\n",
		"Result: ERROR DEP-001 / DEP-001-03 [broken]",
		"  Scan error: osv-scanner exited 127\n",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("missing %q in:\n%s", want, output)
		}
	}

	var report project.VerificationReport
	if err := json.Unmarshal([]byte(okIn(root, "report", "--format", "json")), &report); err != nil {
		t.Fatal(err)
	}
	scans := map[string]*project.ScanSummary{}
	for _, criterion := range report.Requirements[0].Criteria {
		evidence := criterion.Evidence[0]
		if evidence.Type != "analysis" || evidence.Scan == nil {
			t.Fatalf("%s: unexpected evidence %+v", criterion.ID, evidence)
		}
		scans[evidence.Profile] = evidence.Scan
	}
	if scan := scans["violation"]; scan.Violations != 1 || scan.MinimumSeverity != "high" ||
		!slices.Equal(scan.Findings, []project.ScanFinding{{Package: "lodash", Version: "4.17.20", Advisory: "GHSA-35jh-r3h4-6jhm", Severity: "high"}}) {
		t.Fatalf("violation scan: %+v", scan)
	}
	if scan := scans["broken"]; scan.Error != "osv-scanner exited 127" || len(scan.Findings) != 0 {
		t.Fatalf("broken scan: %+v", scan)
	}
	if scan := scans["go"]; scan == nil || scan.Go == nil || scan.Go.Module != "app" || scan.Violations != 1 || scan.Findings[0].Symbol != "lib.Parse" {
		t.Fatalf("Go scan: %+v", scan)
	}
	security := func(want project.DependencyScanSummary, message, color string) {
		t.Helper()
		var report project.VerificationReport
		if err := json.Unmarshal([]byte(okIn(root, "report", "--format", "json")), &report); err != nil {
			t.Fatal(err)
		}
		if got := report.Summary.DependencyScans; got != want {
			t.Fatalf("dependency scans %+v, want %+v", got, want)
		}
		dest := filepath.Join(t.TempDir(), "badges")
		okIn(root, "badges", "--format", "json", "--output", dest)
		var b badge
		if err := json.Unmarshal([]byte(readFile(t, filepath.Join(dest, "security.json"))), &b); err != nil {
			t.Fatal(err)
		}
		if b.Label != "security" || b.Message != message || b.Color != color {
			t.Fatalf("security badge %+v, want %s %s", b, message, color)
		}
	}
	security(project.DependencyScanSummary{Lockfiles: 3, Modules: 1, Compliant: 1, Violating: 2, Incomplete: 1, Violations: 2}, "2 violations", redBadge)
	markdown := okIn(root, "report", "--format", "markdown")
	html := okIn(root, "report", "--format", "html")
	for _, text := range []string{markdown, html} {
		if !strings.Contains(text, "lib.Parse called from app/cmd.main, fixed in v1.1.0") || !strings.Contains(text, "app, 2 modules, 1 called symbol, database") || !strings.Contains(text, "2026-01-02T00:00:00Z") || !strings.Contains(text, "lodash 4.17.20: GHSA-35jh-r3h4-6jhm (high)") || !strings.Contains(text, "Scan error: osv-scanner exited 127") {
			t.Fatalf("the report does not show the scan:\n%s", text)
		}
	}

	// A signed bundle carries the findings to another clone.
	t.Setenv(project.DefaultSigningKey, strings.TrimSpace(string(private)))
	bundle := filepath.Join(t.TempDir(), "scan.zip")
	okIn(root, "evidence", "export", "--revision", "HEAD", "--output", bundle)
	target := filepath.Join(t.TempDir(), "clone")
	git(filepath.Dir(target), "-c", "core.autocrlf=false", "clone", "--quiet", root, target)
	okIn(target, "init")
	okIn(target, "requirements", "import", "--apply")
	if imported := okIn(target, "evidence", "import", bundle); !strings.Contains(imported, "Imported automated evidence: 4") {
		t.Fatalf("unexpected import:\n%s", imported)
	}
	if again := okIn(target, "evidence", "import", bundle); !strings.Contains(again, "Already present: 4") {
		t.Fatalf("reimport:\n%s", again)
	}
	var copied project.VerificationReport
	if err := json.Unmarshal([]byte(okIn(target, "report", "--format", "json")), &copied); err != nil {
		t.Fatal(err)
	}
	for i, criterion := range copied.Requirements[0].Criteria {
		original := report.Requirements[0].Criteria[i].Evidence[0]
		if got := criterion.Evidence[0]; !criterion.Evidence[0].Current || got.Result != original.Result || encodeJSON(t, got.Scan) != encodeJSON(t, original.Scan) {
			t.Fatalf("%s: imported %+v, want %+v", criterion.ID, got, original)
		}
	}

	// The threshold is part of the plan: raising it changes the approval and the outcome.
	write(root, "veritrellis.toml", config("critical"))
	git(root, "commit", "-qam", "Accept high advisories")
	selection := []string{"verify", "--requirement", "DEP-001", "--criterion", "DEP-001-02", "--profile", "violation"}
	plan := okIn(root, append(slices.Clone(selection), "--dry-run")...)
	_, approval, _ := strings.Cut(plan, "Approval: ")
	result := okIn(root, append(selection, "--approve", strings.TrimSpace(approval))...)
	if !strings.Contains(result, "Result: PASSED") || !strings.Contains(result, "Scan: 1 package, 1 finding, 0 at or above critical") {
		t.Fatalf("critical threshold:\n%s", result)
	}
	// Scans of the previous revision are not current.
	security(project.DependencyScanSummary{Lockfiles: 3, Modules: 1, Compliant: 1, Incomplete: 3}, "incomplete", greyBadge)

	// Green needs a current complete scan of every mapped lockfile.
	write(root, "mapping.yaml", "requirements:\n  - id: DEP-001\n    criteria:\n"+
		"      - id: DEP-001-01\n        tests: [compliant/package-lock.json]\n"+
		"      - id: DEP-001-02\n        tests: [violation/package-lock.json]\n")
	git(root, "commit", "-qam", "Stop scanning the broken lockfile")
	okIn(root, "requirements", "import", "--apply")
	if err := json.Unmarshal([]byte(okIn(root, "verify", "--all", "--dry-run", "--format", "json")), &batch); err != nil {
		t.Fatal(err)
	}
	okIn(root, "verify", "--all", "--approve", batch.Approval)
	security(project.DependencyScanSummary{Lockfiles: 2, Compliant: 2}, "compliant", greenBadge)

	write(root, "veritrellis.toml", config("severe"))
	if _, err := vtIn(root, "status"); err == nil || !strings.Contains(err.Error(), "minimum_severity") {
		t.Fatalf("an unknown threshold must be rejected: %v", err)
	}
}

func encodeJSON(t *testing.T, value any) string {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// TestOSVScannerSubprocess stands in for OSV-Scanner: it prints a recorded
// report and exits with the given status.
func TestOSVScannerSubprocess(t *testing.T) {
	at := slices.Index(os.Args, "--")
	if at == -1 || at+2 >= len(os.Args) {
		return
	}
	data, err := os.ReadFile(os.Args[at+1])
	if err != nil {
		t.Fatal(err)
	}
	code, err := strconv.Atoi(os.Args[at+2])
	if err != nil {
		t.Fatal(err)
	}
	fmt.Print(strings.ReplaceAll(string(data), "/project/", ""))
	os.Exit(code)
}
