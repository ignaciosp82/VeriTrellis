package project

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// The pilot keeps OSV-Scanner 2.8.0 output recorded under /project.
func readOSVFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "examples", "dependency-scan", "fixtures", name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func editOSVFixture(t *testing.T, name string, edit func(map[string]any)) []byte {
	t.Helper()
	var report map[string]any
	if err := json.Unmarshal(readOSVFixture(t, name), &report); err != nil {
		t.Fatal(err)
	}
	edit(report)
	data, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func firstOSVPackage(report map[string]any) map[string]any {
	return report["results"].([]any)[0].(map[string]any)["packages"].([]any)[0].(map[string]any)
}

// TestOSVOutcomes applies security.minimum_severity to recorded OSV-Scanner
// reports and keeps package, version, advisory and severity of every finding.
func TestOSVOutcomes(t *testing.T) {
	lodash := []ScanFinding{{Package: "lodash", Version: "4.17.20", Advisory: "GHSA-35jh-r3h4-6jhm", Severity: "high"}}
	for _, tt := range []struct {
		fixture, selector, minimum string
		exit                       int
		want                       string
		scan                       ScanSummary
	}{
		{"osv-compliant.json", "compliant/package-lock.json", "low", 0, "PASSED",
			ScanSummary{Scanner: "osv-scanner", MinimumSeverity: "low", Packages: 1, Findings: []ScanFinding{}}},
		{"osv-violation.json", "violation/package-lock.json", "low", 1, "FAILED",
			ScanSummary{Scanner: "osv-scanner", MinimumSeverity: "low", Packages: 1, Findings: lodash, Violations: 1}},
		{"osv-violation.json", "violation/package-lock.json", "high", 1, "FAILED",
			ScanSummary{Scanner: "osv-scanner", MinimumSeverity: "high", Packages: 1, Findings: lodash, Violations: 1}},
		{"osv-violation.json", "violation/package-lock.json", "critical", 1, "PASSED",
			ScanSummary{Scanner: "osv-scanner", MinimumSeverity: "critical", Packages: 1, Findings: lodash}},
	} {
		got, scan := osvOutcome(readOSVFixture(t, tt.fixture), false, "/project", tt.selector, tt.exit, tt.minimum, "")
		if got != tt.want || !reflect.DeepEqual(*scan, tt.scan) {
			t.Errorf("%s at %s: got %s %+v, want %s %+v", tt.fixture, tt.minimum, got, *scan, tt.want, tt.scan)
		}
		if !validScan(scan, got) {
			t.Errorf("%s at %s: the summary does not validate", tt.fixture, tt.minimum)
		}
	}
}

// TestOSVIgnoresOtherAdvisoryMetadata reads only the severity from
// database_specific, whose other fields each advisory database defines freely.
func TestOSVIgnoresOtherAdvisoryMetadata(t *testing.T) {
	report := editOSVFixture(t, "osv-violation.json", func(report map[string]any) {
		vulnerability := firstOSVPackage(report)["vulnerabilities"].([]any)[0].(map[string]any)
		metadata := vulnerability["database_specific"].(map[string]any)
		metadata["symbol"], metadata["caller"], metadata["fixed_version"] = []string{"template"}, 1, map[string]any{}
	})
	if got, scan := osvOutcome(report, false, "/project", "violation/package-lock.json", 1, "low", ""); got != "FAILED" || scan.Violations != 1 {
		t.Fatalf("got %s %+v", got, *scan)
	}
}

// TestOSVRejectsIncoherentReports gives ERROR, with a reason and no findings,
// whenever the scanner's exit code and JSON report do not add up.
func TestOSVSeverityOfAliases(t *testing.T) {
	report := func(advisories string) []byte {
		return []byte(`{"results":[{"source":{"path":"/app/go.mod","type":"lockfile"},"packages":[{"package":{"name":"golang.org/x/text","version":"0.3.5"},"vulnerabilities":[` + advisories + `]}]}]}`)
	}
	const (
		native = `{"id":"GO-2021-0113","aliases":["CVE-2021-38561","GHSA-ppp9-7jff-5vj2"]}`
		github = `{"id":"GHSA-ppp9-7jff-5vj2","aliases":["CVE-2021-38561","GO-2021-0113"],"database_specific":{"severity":"HIGH"}}`
	)
	for _, advisories := range []string{
		native + "," + github,
		`{"id":"GO-2021-0113"},` + github,
		native + `,{"id":"GHSA-ppp9-7jff-5vj2","aliases":7,"database_specific":{"severity":"HIGH"}}`,
	} {
		scan, err := normalizeOSV(report(advisories), false, "/app", "go.mod", 1, "high")
		if err != nil || scan.Violations != 2 || len(scan.Findings) != 2 || scan.Findings[0].Severity != "high" {
			t.Errorf("%s: unexpected scan %+v, %v", advisories, scan, err)
		}
	}
	// Another advisory of the package, or a shared CVE alone, says nothing.
	for _, other := range []string{"", `,{"id":"GHSA-xxxx-xxxx-xxxx","aliases":["CVE-2021-38561"],"database_specific":{"severity":"LOW"}}`} {
		if _, err := normalizeOSV(report(native+other), false, "/app", "go.mod", 1, "high"); err == nil || !strings.Contains(err.Error(), "GO-2021-0113 has no GitHub advisory severity") {
			t.Errorf("expected an unknown severity, got %v", err)
		}
	}
}

func TestOSVRejectsIncoherentReports(t *testing.T) {
	violation := readOSVFixture(t, "osv-violation.json")
	compliant := readOSVFixture(t, "osv-compliant.json")
	noSeverity := editOSVFixture(t, "osv-violation.json", func(report map[string]any) {
		vulnerability := firstOSVPackage(report)["vulnerabilities"].([]any)[0].(map[string]any)
		delete(vulnerability["database_specific"].(map[string]any), "severity")
	})
	cvssOnly := editOSVFixture(t, "osv-violation.json", func(report map[string]any) {
		vulnerability := firstOSVPackage(report)["vulnerabilities"].([]any)[0].(map[string]any)
		vulnerability["database_specific"].(map[string]any)["severity"] = 7.2
	})
	noAdvisory := editOSVFixture(t, "osv-violation.json", func(report map[string]any) {
		firstOSVPackage(report)["vulnerabilities"].([]any)[0].(map[string]any)["id"] = " "
	})
	noVersion := editOSVFixture(t, "osv-compliant.json", func(report map[string]any) {
		firstOSVPackage(report)["package"].(map[string]any)["version"] = ""
	})
	noPackages := editOSVFixture(t, "osv-compliant.json", func(report map[string]any) {
		report["results"].([]any)[0].(map[string]any)["packages"] = []any{}
	})
	twoSources := editOSVFixture(t, "osv-compliant.json", func(report map[string]any) {
		results := report["results"].([]any)
		report["results"] = append(results, results[0])
	})
	directory := editOSVFixture(t, "osv-compliant.json", func(report map[string]any) {
		report["results"].([]any)[0].(map[string]any)["source"].(map[string]any)["type"] = "directory"
	})
	for _, tt := range []struct {
		name, selector string
		output         []byte
		truncated      bool
		exit           int
		reason         string
	}{
		{"scanner error", "violation/package-lock.json", violation, false, 127, "exited 127"},
		{"no lockfile", "violation/package-lock.json", nil, false, 128, "no packages found"},
		{"truncated", "violation/package-lock.json", violation, true, 1, "exceeds"},
		{"table output", "violation/package-lock.json", []byte("╭──╮"), false, 1, "--format json"},
		{"no results", "violation/package-lock.json", []byte("{}"), false, 0, "no results"},
		{"findings without exit code", "violation/package-lock.json", violation, false, 0, "disagrees"},
		{"exit code without findings", "compliant/package-lock.json", compliant, false, 1, "disagrees"},
		{"other lockfile", "other/package-lock.json", violation, false, 1, "exactly the lockfile"},
		{"suffix of another name", "package-lock.json", []byte(strings.ReplaceAll(string(compliant), "/project/compliant/package-lock.json", "/project/xpackage-lock.json")), false, 0, "exactly the lockfile"},
		{"two sources", "compliant/package-lock.json", twoSources, false, 0, "exactly the lockfile"},
		{"not a lockfile", "compliant/package-lock.json", directory, false, 0, "exactly the lockfile"},
		{"no severity", "violation/package-lock.json", noSeverity, false, 1, "no GitHub advisory severity"},
		{"numeric severity", "violation/package-lock.json", cvssOnly, false, 1, "no GitHub advisory severity"},
		{"no advisory", "violation/package-lock.json", noAdvisory, false, 1, "no advisory identifier"},
		{"no version", "compliant/package-lock.json", noVersion, false, 0, "no name or version"},
		{"without --all-packages", "compliant/package-lock.json", noPackages, false, 0, "--all-packages"},
	} {
		got, scan := osvOutcome(tt.output, tt.truncated, "/project", tt.selector, tt.exit, "high", "")
		if got != "ERROR" || !strings.Contains(scan.Error, tt.reason) || len(scan.Findings) != 0 || !validScan(scan, got) {
			t.Errorf("%s: got %s %+v, want ERROR mentioning %q", tt.name, got, *scan, tt.reason)
		}
	}
	if _, scan := osvOutcome(nil, false, "/project", "a/package-lock.json", 127, "high", "no offline database"); scan.Error != "osv-scanner exited 127: no offline database" {
		t.Errorf("diagnostic: %q", scan.Error)
	}
	if _, scan := osvOutcome([]byte("{}"), false, "/project", "a/package-lock.json", 0, "high", "warning"); scan.Error != "the scanner report has no results" {
		t.Errorf("a clean exit keeps its own reason: %q", scan.Error)
	}
	tail := stderrTail{}
	tail.Write([]byte(strings.Repeat("x", 5000) + "\nfirst\r\nlast line\n\n"))
	if got := tail.lastLine(); got != "last line" || len(tail.data) > 4096 {
		t.Errorf("tail: %q", got)
	}
	windows := strings.ReplaceAll(string(compliant), `"/project/compliant/package-lock.json"`, `"C:\\project\\compliant\\package-lock.json"`)
	docker := strings.ReplaceAll(string(compliant), "/project/", "/work/")
	for root, output := range map[string]string{"C:/project": windows, "/work": docker} {
		if got, scan := osvOutcome([]byte(output), false, root, "compliant/package-lock.json", 0, "high", ""); got != "PASSED" {
			t.Errorf("path forms: got %s %+v", got, *scan)
		}
	}
}

func TestOSVProfileSettings(t *testing.T) {
	for _, selector := range []string{"", "/abs/package-lock.json", "../package-lock.json", "a/../package-lock.json", `web\package-lock.json`, "./package-lock.json", "."} {
		if validateOSVProfile(verificationProfile{Selector: selector}) == nil {
			t.Errorf("accepted selector %q", selector)
		}
	}
	for _, selector := range []string{"package-lock.json", "web/package-lock.json", "go.mod"} {
		if err := validateOSVProfile(verificationProfile{Selector: selector}); err != nil {
			t.Errorf("rejected selector %q: %v", selector, err)
		}
	}
	for _, label := range []string{"", "low", "moderate", "high", "critical"} {
		if err := validateMinimumSeverity(label); err != nil {
			t.Errorf("rejected %q: %v", label, err)
		}
	}
	for _, label := range []string{"medium", "HIGH", "none"} {
		if validateMinimumSeverity(label) == nil {
			t.Errorf("accepted %q", label)
		}
	}
	root := t.TempDir()
	config := `[project]
name = "scan"
root = "."

[security]
execution_mode = "local"
allow_network = true
%s
[profiles.scan]
selector = "package-lock.json"
command = [%q]
result_format = "osv-scanner"
timeout_seconds = 5

[profiles.plain]
selector = "plain"
command = [%q]
timeout_seconds = 5
`
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	resolve := func(severity, profile string) (resolvedProfile, error) {
		t.Helper()
		path := filepath.Join(root, ConfigFile)
		content := fmt.Sprintf(strings.Replace(config, "%s", severity, 1), filepath.ToSlash(executable), filepath.ToSlash(executable))
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		cfg, _, err := loadConfiguration(path, "scan")
		if err != nil {
			return resolvedProfile{}, err
		}
		return resolveProfile(t.Context(), cfg, profile)
	}
	if profile, err := resolve("", "scan"); err != nil || profile.minimumSeverity != "low" {
		t.Fatalf("default threshold: %q, %v", profile.minimumSeverity, err)
	}
	if profile, err := resolve(`minimum_severity = "high"`, "scan"); err != nil || profile.minimumSeverity != "high" {
		t.Fatalf("configured threshold: %q, %v", profile.minimumSeverity, err)
	}
	if profile, err := resolve(`minimum_severity = "high"`, "plain"); err != nil || profile.minimumSeverity != "" {
		t.Fatalf("a plain profile has no threshold: %q, %v", profile.minimumSeverity, err)
	}
	if _, err := resolve(`minimum_severity = "medium"`, "scan"); err == nil || !strings.Contains(err.Error(), "minimum_severity") {
		t.Fatalf("invalid threshold accepted: %v", err)
	}
	plain := VerificationPlan{Profile: "plain", ResultFormat: "exit-code"}
	data, _ := json.Marshal(plain)
	if strings.Contains(string(data), "minimum_severity") {
		t.Fatal("plans without a scanner must keep their approval digest")
	}
	high, low := plain, plain
	high.MinimumSeverity, low.MinimumSeverity = "high", "low"
	if high.runKey() == low.runKey() {
		t.Fatal("the threshold must be part of the run key")
	}
	declared := verificationProfile{Selector: "plain", Command: []string{"go"}, TimeoutSeconds: 5}
	portable, _ := plain.contextHashes(declared)
	highPortable, _ := high.contextHashes(declared)
	if portable == highPortable {
		t.Fatal("the threshold must be part of the portable context")
	}
}

func TestValidScan(t *testing.T) {
	finding := ScanFinding{Package: "lodash", Version: "4.17.20", Advisory: "GHSA-35jh-r3h4-6jhm", Severity: "high"}
	failed := &ScanSummary{Scanner: "osv-scanner", MinimumSeverity: "high", Packages: 1, Findings: []ScanFinding{finding}, Violations: 1}
	passed := &ScanSummary{Scanner: "osv-scanner", MinimumSeverity: "critical", Packages: 1, Findings: []ScanFinding{finding}}
	incomplete := osvIncomplete("high", "the scan did not finish before the profile timeout")
	for _, tt := range []struct {
		scan   *ScanSummary
		result string
		want   bool
	}{
		{nil, "PASSED", true},
		{failed, "FAILED", true},
		{failed, "PASSED", false},
		{passed, "PASSED", true},
		{passed, "FAILED", false},
		{incomplete, "TIMEOUT", true},
		{incomplete, "ERROR", true},
		{incomplete, "PASSED", false},
		{failed, "SKIPPED", false},
		{&ScanSummary{Scanner: "osv-scanner", MinimumSeverity: "high", Packages: 1, Findings: []ScanFinding{finding}}, "PASSED", false},
		{&ScanSummary{Scanner: "other", MinimumSeverity: "high", Packages: 1, Findings: []ScanFinding{}}, "PASSED", false},
		{&ScanSummary{Scanner: "osv-scanner", MinimumSeverity: "medium", Packages: 1, Findings: []ScanFinding{}}, "PASSED", false},
		{&ScanSummary{Scanner: "osv-scanner", MinimumSeverity: "high", Packages: 0, Findings: []ScanFinding{}}, "PASSED", false},
		{&ScanSummary{Scanner: "osv-scanner", MinimumSeverity: "low", Packages: 1, Findings: []ScanFinding{{Package: "a", Version: "1", Advisory: "X", Severity: "severe"}}, Violations: 1}, "FAILED", false},
	} {
		if got := validScan(tt.scan, tt.result); got != tt.want {
			t.Errorf("%+v %s: got %v", tt.scan, tt.result, got)
		}
	}
	stored := encodeScan(failed)
	decoded, err := decodeScan(stored)
	if err != nil || !reflect.DeepEqual(decoded, failed) || encodeScan(nil) != "" {
		t.Fatalf("round trip: %+v, %v", decoded, err)
	}
	lines := ScanLines(passed)
	if len(lines) != 2 || lines[0] != "Scan: 1 package, 1 finding, 0 at or above critical" || lines[1] != "lodash 4.17.20: GHSA-35jh-r3h4-6jhm (high)" {
		t.Fatalf("lines: %q", lines)
	}
	if lines := ScanLines(incomplete); len(lines) != 1 || !strings.HasPrefix(lines[0], "Scan error: ") {
		t.Fatalf("incomplete lines: %q", lines)
	}
}

// TestScanMigration upgrades a schema 8 database: older evidence reads without
// a scan, and new evidence keeps its summary.
func TestScanMigration(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err = migrate(ctx, conn, "demo"); err != nil {
		t.Fatal(err)
	}
	if _, err = conn.ExecContext(ctx, `
	ALTER TABLE verification_evidence DROP COLUMN mutation_json; `+dropHistorySchema+` DROP TABLE agent_request;
	ALTER TABLE verification_evidence DROP COLUMN scan_json;
	PRAGMA user_version=8;
	INSERT INTO verification_evidence(criterion_id,revision,selector,profile,plan_hash,environment_hash,command_json,result,duration_ms,evidence_uid)
	VALUES(1,'old','package-lock.json','scan','plan','env','[]','FAILED',1,'old')`); err != nil {
		t.Fatal(err)
	}
	read := func(version int) []HistoricalEvidence {
		t.Helper()
		rows := []CriterionDetails{{rowID: 1}}
		if err := readEvidence(ctx, conn, []*CriterionDetails{&rows[0]}, version); err != nil {
			t.Fatal(err)
		}
		return rows[0].Evidence
	}
	if e := read(8); len(e) != 1 || e[0].Scan != nil {
		t.Fatalf("schema 8: %+v", e)
	}
	if err = migrate(ctx, conn, "demo"); err != nil {
		t.Fatal(err)
	}
	if version, err := databaseVersion(ctx, conn, false); err != nil || version != schemaVersion {
		t.Fatalf("version %d, err %v", version, err)
	}
	scan := osvIncomplete("high", "osv-scanner exited 127")
	if _, err = conn.ExecContext(ctx, `
	INSERT INTO verification_evidence(criterion_id,revision,selector,profile,plan_hash,environment_hash,command_json,result,duration_ms,evidence_uid,recorded_at,scan_json)
	VALUES(1,'new','package-lock.json','scan','plan','env','[]','ERROR',1,'new','2999-01-01T00:00:00.000Z',?)`, encodeScan(scan)); err != nil {
		t.Fatal(err)
	}
	e := read(schemaVersion)
	if len(e) != 2 || !reflect.DeepEqual(e[0].Scan, scan) || e[1].Scan != nil {
		t.Fatalf("schema 9: %+v", e)
	}
}
