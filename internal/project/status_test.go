package project

import "testing"

func TestEvaluateRequirementUsesCurrentChecks(t *testing.T) {
	first := CriterionDetails{
		ID: "AC-001", Tests: []TestLink{{Selector: "test-site"}},
		Evidence: []HistoricalEvidence{
			{ID: 2, Result: "FAILED", Selector: "test-site", profile: "web"},
			{ID: 1, Result: "PASSED", Selector: "test-site", profile: "web"},
		},
	}
	second := CriterionDetails{ID: "AC-002", Tests: []TestLink{{Selector: "test-api"}}}
	item := RequirementDetails{ID: "REQ-001", Criteria: []CriterionDetails{first, second}}
	latestPass := func(_ CriterionDetails, evidence HistoricalEvidence) bool { return evidence.ID == 1 }
	allCurrent := func(_ CriterionDetails, _ HistoricalEvidence) bool { return true }
	if got := evaluateRequirement(item, latestPass, nil); got.State != "PARTIALLY_VERIFIED" ||
		got.Criteria[0].State != "VERIFIED" || got.Criteria[1].State != "PENDING" {
		t.Fatalf("expected a partial requirement, got %+v", got)
	}
	if got := evaluateRequirement(item, allCurrent, nil); got.State != "FAILED" || len(got.Criteria[0].Checks[0].Evidence) != 1 {
		t.Fatalf("expected the latest failure to take precedence, got %+v", got)
	}
	first.Evidence[0].Result = "TIMEOUT"
	item.Criteria[0] = first
	if got := evaluateRequirement(item, allCurrent, nil); got.State != "NEEDS_REVIEW" || got.Criteria[0].State != "PENDING" {
		t.Fatalf("expected the newer timeout to supersede the pass, got %+v", got)
	}
}
