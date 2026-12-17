package project

import "testing"

func TestCompareEvidenceClassifications(t *testing.T) {
	base := VerificationPlan{Revision: "base", Selector: "check", Profile: "test", Approval: "base-plan"}
	head := VerificationPlan{Revision: "head", Selector: "check", Profile: "test", Approval: "head-plan"}
	for _, tt := range []struct {
		before, after, baselineHash, want string
	}{
		{"PASSED", "FAILED", "base-plan", "REGRESSION"},
		{"FAILED", "FAILED", "base-plan", "PREEXISTING_FAILURE"},
		{"FAILED", "PASSED", "base-plan", "FIXED"},
		{"PASSED", "FAILED", "old-plan", "INCOMPARABLE"},
		{"", "FAILED", "", "NEW_FAILURE"},
		{"PASSED", "SKIPPED", "base-plan", "SKIPPED"},
		{"PASSED", "TIMEOUT", "base-plan", "INDETERMINATE"},
		{"PASSED", "", "base-plan", "NOT_RUN"},
	} {
		t.Run(tt.want, func(t *testing.T) {
			check := ComparedCheck{}
			var evidence []HistoricalEvidence
			if tt.after != "" {
				evidence = append(evidence, HistoricalEvidence{ID: 2, Revision: "head", Selector: "check", profile: "test", planHash: "head-plan", Result: tt.after})
			}
			if tt.before != "" {
				evidence = append(evidence, HistoricalEvidence{ID: 1, Revision: "base", Selector: "check", profile: "test", planHash: tt.baselineHash, Result: tt.before})
			}
			classifyCheck(&check, evidence, base, head, verificationProfile{}, matchStrict)
			if check.State != tt.want {
				t.Fatalf("got %s, want %s", check.State, tt.want)
			}
		})
	}
}
