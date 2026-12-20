package project

import (
	"testing"
	"time"
)

func TestReleaseDecision(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	policy := ReleasePolicy(nil)
	if *policy.Rules.Minimum != 100 || *policy.Rules.Maximum != 0 {
		t.Fatalf("release defaults must be strict: %+v", policy.Rules)
	}
	half := 50
	custom := GatePolicy{}
	custom.Rules.Minimum = &half
	if got := ReleasePolicy(&custom); *got.Rules.Minimum != 50 || *got.Rules.Maximum != 0 || custom.Rules.Maximum != nil {
		t.Fatalf("a policy keeps its thresholds and gains the missing ones without being modified: %+v", got.Rules)
	}
	base, target := ReleaseRevision{"v1", "base"}, ReleaseRevision{"HEAD", "head"}
	report := func(criteria ...ReportCriterion) VerificationReport {
		states := map[string]int{}
		for _, c := range criteria {
			states[c.State]++
		}
		requirementState := stateVerified
		if states[stateFailed] > 0 {
			requirementState = stateFailed
		} else if states[statePending] > 0 {
			requirementState = stateNeedsReview
		}
		return VerificationReport{Revision: "head",
			Summary:      ReportSummary{RequirementStates: map[string]int{requirementState: 1}, CriterionStates: states},
			Requirements: []ReportRequirement{{ID: "REQ-1", State: requirementState, Criteria: criteria}},
			Comparison:   &RevisionDiff{Base: "base", Head: "head", Checks: []ComparedCheck{{Requirement: "REQ-1", Criterion: "C-1", Selector: "t", State: "PASSED"}}},
			Evolution:    &ReportEvolution{}}
	}
	criterion := func(id, state string, manual bool) ReportCriterion {
		c := ReportCriterion{CriterionStatus: CriterionStatus{ID: id, State: state, Manual: manual}}
		if !manual {
			check := CheckStatus{Selector: "t", State: state}
			if state != statePending {
				check.Evidence = []CurrentEvidence{{ID: 1, Profile: "p", Result: map[string]string{stateVerified: "PASSED", stateFailed: "FAILED"}[state]}}
			}
			c.Checks = []CheckStatus{check}
		}
		return c
	}
	if got := assessRelease(report(criterion("C-1", stateVerified, false)), base, target, policy, "", now); got.Decision != ReleaseApproved {
		t.Fatalf("verified candidate: %+v", got)
	}
	got := assessRelease(report(criterion("C-1", stateVerified, false), criterion("C-2", statePending, true)), base, target, policy, "", now)
	if got.Decision != ReleaseIncomplete || len(got.Missing) != 1 || got.Missing[0].Criterion != "C-2" {
		t.Fatalf("a pending manual review blocks approval: %+v", got)
	}
	got = assessRelease(report(criterion("C-1", stateFailed, false), criterion("C-2", statePending, false)), base, target, policy, "", now)
	if got.Decision != ReleaseRejected || len(got.Failures) != 1 || len(got.Missing) != 1 {
		t.Fatalf("a confirmed failure outranks missing evidence: %+v", got)
	}
	empty := VerificationReport{Revision: "head", Summary: ReportSummary{RequirementStates: map[string]int{}}, Comparison: &RevisionDiff{}}
	if got := assessRelease(empty, base, target, policy, "", now); got.Decision != ReleaseIncomplete {
		t.Fatalf("a project without requirements cannot be approved: %+v", got)
	}
}
