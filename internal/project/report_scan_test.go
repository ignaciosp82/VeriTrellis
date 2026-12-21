package project

import "testing"

func TestDependencyScanSummary(t *testing.T) {
	scan := func(result string, violations int, current bool) ReportEvidence {
		summary := &ScanSummary{Scanner: "osv-scanner", MinimumSeverity: "low", Packages: 1, Findings: []ScanFinding{}, Violations: violations}
		if result == "ERROR" {
			summary.Error = "osv-scanner exited 127"
		}
		return ReportEvidence{Result: result, Selector: "web/package-lock.json", Current: current, Scan: summary}
	}
	check := func(state string) CheckStatus { return CheckStatus{Selector: "web/package-lock.json", State: state} }
	lockfiles := map[scanTarget]targetScan{}
	add := func(name string, c CheckStatus, evidence []ReportEvidence, profile bool) {
		if state, ok := scanCheck(c, evidence, "osv-scanner", profile); ok {
			key := scanTarget{"osv-scanner", name}
			lockfiles[key] = lockfiles[key].worst(state)
		}
	}
	// One lockfile mapped to three criteria counts once, with its worst state.
	add("web", check(stateVerified), []ReportEvidence{scan("PASSED", 0, true)}, true)
	add("web", check(stateFailed), []ReportEvidence{scan("FAILED", 2, true)}, true)
	add("web", check(statePending), []ReportEvidence{scan("FAILED", 5, false)}, true)
	// A profile without current evidence is incomplete; so is an error.
	add("api", check(statePending), nil, true)
	add("cli", check(statePending), []ReportEvidence{scan("ERROR", 0, true)}, false)
	// Evidence of another profile format is not a scan.
	add("docs", check(stateVerified), []ReportEvidence{{Result: "PASSED", Selector: "web/package-lock.json", Current: true}}, false)
	// Scan evidence still counts after its profile was removed.
	add("old", check(stateVerified), []ReportEvidence{scan("PASSED", 0, true)}, false)
	got := summarizeScans(lockfiles)
	want := DependencyScanSummary{Lockfiles: 4, Compliant: 1, Violating: 1, Incomplete: 2, Violations: 2}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}
