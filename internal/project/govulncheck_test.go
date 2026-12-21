package project

import (
	"strings"
	"testing"
)

func TestGoVulncheck(t *testing.T) {
	const clean = `{"config":{"scanner_name":"govulncheck","scanner_version":"v1.11.0","scan_level":"symbol","scan_mode":"source","db":"file:///db","db_last_modified":"2026-01-02T00:00:00Z"}}
{"SBOM":{"roots":["app/cmd"],"modules":[{"path":"app"},{"path":"lib","version":"v1"}]}}
{"progress":{"message":"checking"}}
{"osv":{"id":"GO-1"}}`
	const imported = clean + `{"finding":{"osv":"GO-1","trace":[{"module":"lib","version":"v1","package":"lib/p"}]}}`
	const call = `{"finding":{"osv":"GO-1","fixed_version":"v2","trace":[{"module":"lib","version":"v1","package":"lib/p","receiver":"*T","function":"Parse"},{"package":"app","function":"main"}]}}`
	zero, bad := 0, 3
	run := func(raw string, code *int, truncated bool, state, want string) *ScanSummary {
		t.Helper()
		var output goTestOutput
		output.data.WriteString(raw)
		output.truncated = truncated
		got, scan := goScanOutcome("app", VerificationResult{Outcome: state, ExitCode: code}, output, stderrTail{data: []byte("diagnostic")})
		if got != want || !validScan(scan, got) {
			t.Fatalf("got %s %+v, want %s", got, scan, want)
		}
		return scan
	}
	run(clean, &zero, false, "PASSED", "PASSED")
	s := run(imported, &zero, false, "PASSED", "PASSED")
	if len(s.Go.NotCalled) != 1 || s.Go.NotCalled[0] != "GO-1" || !strings.Contains(strings.Join(ScanLines(s), " "), "Not called: GO-1") {
		t.Fatal(s)
	}
	s = run(imported+call+call, &zero, false, "PASSED", "FAILED")
	if s.Violations != 1 || len(s.Go.NotCalled) != 0 || s.Findings[0] != (ScanFinding{Package: "lib", Version: "v1", Advisory: "GO-1", Fixed: "v2", Symbol: "lib/p.T.Parse", Caller: "app.main"}) || validScan(s, "PASSED") {
		t.Fatal(s)
	}
	s.Findings[0].Version = "v3"
	if validScan(s, "FAILED") {
		t.Fatal("accepted inconsistent version")
	}
	for _, raw := range []string{"", clean + "{", clean + clean, clean + "{}",
		strings.Replace(clean, "symbol", "module", 1),
		strings.Replace(clean, "db_last_modified", "other", 1),
		strings.Replace(clean, "app/cmd", "apple/cmd", 1),
		strings.Replace(clean, `"app"`, `"other"`, 1),
		clean + strings.Replace(call, "GO-1", "GO-2", 1),
		clean + strings.Replace(call, "v1", "v3", 1), clean + `{"finding":{}}`,
	} {
		run(raw, &zero, false, "PASSED", "ERROR")
	}
	if scan := run(clean, &bad, false, "FAILED", "ERROR"); !strings.Contains(scan.Error, "diagnostic") {
		t.Fatal(scan)
	}
	run(clean, &zero, true, "PASSED", "ERROR")
	run("", nil, false, "ERROR", "ERROR")
	run("", nil, false, "TIMEOUT", "TIMEOUT")
}
