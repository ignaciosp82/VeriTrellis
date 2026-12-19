package main

import (
	"encoding/json"
	"strings"
	"testing"

	"veritrellis/internal/project"
)

func TestInteractiveReport(t *testing.T) {
	const attack = "</script><script>alert(1)</script>"
	report := project.VerificationReport{Project: attack, Requirements: []project.ReportRequirement{
		{ID: "REQ-1", Criteria: []project.ReportCriterion{{
			CriterionStatus: project.CriterionStatus{ID: "C-1", State: "PENDING"},
			Body:            attack, Evidence: []project.ReportEvidence{{ID: 1, Anchor: "evidence-automated-1", Selector: attack}},
			ManualHistory: []project.ReportManualReview{{ManualEvidence: project.ManualEvidence{ID: 2, Description: attack}, Anchor: "evidence-manual-2"}},
		}}},
	}}
	report.Summary.CriterionStates = map[string]int{"PENDING": 1}
	for _, pilots := range [][]pilotResult{nil, {{Title: attack, Result: "FAILED", Detail: attack}}} {
		var out strings.Builder
		if err := writeHTMLReport(&out, report, pilots, nil); err != nil {
			t.Fatal(err)
		}
		page := out.String()
		if strings.Contains(page, attack) || strings.Count(page, "<script") != 2 || !strings.Contains(page, "<script>"+dashboardJS+"</script>") {
			t.Fatal("unexpected executable content")
		}
		for _, anchor := range []string{"evidence-automated-1", "evidence-manual-2", "full", "dashboard", "evidence_type", "origin", "method", "freshness"} {
			if !strings.Contains(page, `id="`+anchor+`"`) {
				t.Fatal(anchor)
			}
		}
		_, tail, ok := strings.Cut(page, `<script type="application/json" id="data">`)
		raw, _, end := strings.Cut(tail, "</script>")
		var data htmlData
		if !ok || !end || json.Unmarshal([]byte(raw), &data) != nil || data.Project != attack || data.Summary.CriterionStates["PENDING"] != 1 || len(data.Pilots) != len(pilots) {
			t.Fatalf("invalid dashboard data: %.120s", raw)
		}
		if len(pilots) > 0 && data.Pilots[0] != pilots[0] {
			t.Fatal("pilot data changed")
		}
	}
}
