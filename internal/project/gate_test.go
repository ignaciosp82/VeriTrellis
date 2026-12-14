package project

import (
	"strings"
	"testing"
	"time"
)

func TestQualityGates(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	read := func(text string) GatePolicy {
		t.Helper()
		policy, err := ReadGatePolicy(strings.NewReader("[quality_gates]\n" + text))
		if err != nil {
			t.Fatal(err)
		}
		return policy
	}
	const limits = "minimum_verified_percentage=50\nmaximum_regressions=0"
	p := read(limits)
	report := VerificationReport{Revision: "head", Requirements: make([]ReportRequirement, 2),
		Summary:    ReportSummary{RequirementStates: map[string]int{stateVerified: 1, stateFailed: 1}},
		Comparison: &RevisionDiff{Base: "base", Checks: []ComparedCheck{{State: "PASSED"}}}, Evolution: &ReportEvolution{}}
	if got := p.Evaluate(report, true, now); got.Result != "PASSED" || *got.Rules[0].Observed != 50 {
		t.Fatal(got)
	}
	if got := p.Evaluate(report, false, now); got.Result != "INDETERMINATE" {
		t.Fatal(got)
	}
	report.Summary.ConfirmedRegressions = 1
	if got := p.Evaluate(report, true, now); got.Result != "FAILED" {
		t.Fatal(got)
	}
	report.Summary.ConfirmedRegressions = 0
	report.Evolution.Requirements = []RequirementEvolution{{Changes: []EvolutionChange{{Kind: "automated", State: "MISSING_EVIDENCE"}}}}
	if got := p.Evaluate(report, true, now); got.Result != "INDETERMINATE" {
		t.Fatal(got)
	}
	report.Summary.RequirementStates = map[string]int{stateFailed: 2}
	if got := p.Evaluate(report, true, now); got.Result != "FAILED" {
		t.Fatal(got)
	}
	waiver := read(`minimum_verified_percentage=51
[[exceptions]]
rule="minimum_verified_percentage"
owner="release"
reason="tracked defect"
expires=2026-01-01T00:00:00Z`)
	if got := waiver.Evaluate(report, true, now); got.Result != "FAILED" || got.Rules[0].Waived {
		t.Fatal(got)
	}
	active := now.Add(-time.Second)
	if got := waiver.Evaluate(report, true, active); got.Result != "PASSED" || !got.Rules[0].Waived || got.Rules[0].Result != "FAILED" {
		t.Fatal(got)
	}
	if got := waiver.Evaluate(VerificationReport{}, false, active); got.Result != "INDETERMINATE" || got.Rules[0].Waived {
		t.Fatal(got)
	}
	for _, bad := range []string{"", "maximum_regressions=-1", "minimum_verified_percentage=101", limits + "\nunknown=1", limits + "\n[[exceptions]]\nowner='ops'"} {
		if _, err := ReadGatePolicy(strings.NewReader("[quality_gates]\n" + bad)); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}
