package project

import "strconv"

type ReportEvolution struct {
	Base         string                 `json:"base"`
	Head         string                 `json:"head"`
	Counts       map[string]int         `json:"counts"`
	Requirements []RequirementEvolution `json:"requirements"`
}

type RequirementEvolution struct {
	ID      string            `json:"id"`
	Title   string            `json:"title"`
	Changes []EvolutionChange `json:"changes"`
}

type EvolutionChange struct {
	Criterion string                `json:"criterion"`
	Kind      string                `json:"kind"`
	Selector  string                `json:"selector,omitempty"`
	Profile   string                `json:"profile,omitempty"`
	State     string                `json:"state"`
	Reason    string                `json:"reason,omitempty"`
	Base      *EvolutionEvidenceRef `json:"base_evidence,omitempty"`
	Head      *EvolutionEvidenceRef `json:"head_evidence,omitempty"`
}

type EvolutionEvidenceRef struct {
	ID       int64  `json:"id"`
	Fragment string `json:"fragment"`
	Result   string `json:"result"`
}

func evidenceAnchor(kind string, id int64) string {
	return "evidence-" + kind + "-" + strconv.FormatInt(id, 10)
}

func summarizeEvolution(diff *RevisionDiff, requirements []ReportRequirement) *ReportEvolution {
	summary := &ReportEvolution{Base: diff.Base, Head: diff.Head, Counts: map[string]int{}, Requirements: []RequirementEvolution{}}
	type criterionKey struct{ requirement, criterion string }
	checks := make(map[criterionKey][]ComparedCheck)
	for _, check := range diff.Checks {
		key := criterionKey{check.Requirement, check.Criterion}
		checks[key] = append(checks[key], check)
	}
	for _, requirement := range requirements {
		group := RequirementEvolution{ID: requirement.ID, Title: requirement.Title}
		for _, criterion := range requirement.Criteria {
			for _, check := range checks[criterionKey{requirement.ID, criterion.ID}] {
				change := automatedEvolution(diff, criterion, check)
				if change.State != "" {
					group.Changes = append(group.Changes, change)
				}
			}
			if criterion.Manual {
				change := manualEvolution(diff, criterion)
				if change.State != "" {
					group.Changes = append(group.Changes, change)
				}
			} else if len(checks[criterionKey{requirement.ID, criterion.ID}]) == 0 {
				group.Changes = append(group.Changes, EvolutionChange{
					Criterion: criterion.ID, Kind: "automated", State: "MISSING_EVIDENCE", Reason: "No mapped check for this criterion.",
				})
			}
		}
		if len(group.Changes) > 0 {
			summary.Requirements = append(summary.Requirements, group)
			for _, change := range group.Changes {
				summary.Counts[change.State]++
			}
		}
	}
	return summary
}

func automatedEvolution(diff *RevisionDiff, criterion ReportCriterion, check ComparedCheck) EvolutionChange {
	change := EvolutionChange{Criterion: check.Criterion, Kind: "automated", Selector: check.Selector, Profile: check.Profile}
	var observedBase, observedHead *EvolutionEvidenceRef
	for _, record := range criterion.Evidence {
		if record.Selector != check.Selector || record.Profile != check.Profile {
			continue
		}
		if record.Revision == diff.Base && (observedBase == nil || record.ID == check.BaseEvidence) {
			observedBase = &EvolutionEvidenceRef{record.ID, "#" + record.Anchor, record.Result}
		}
		if record.Revision == diff.Head && (observedHead == nil || record.ID == check.HeadEvidence) {
			observedHead = &EvolutionEvidenceRef{record.ID, "#" + record.Anchor, record.Result}
		}
	}
	change.Base, change.Head = observedBase, observedHead
	switch check.State {
	case "BLOCKED", "NO_PROFILE", "UNMAPPED_CHECK", "REMOVED_TEST":
		change.State, change.Reason = "UNAVAILABLE", check.State
		if check.Reason != "" {
			change.Reason += ": " + check.Reason
		}
	case "INCOMPARABLE":
		change.State, change.Reason = "INCOMPARABLE", "Recorded evidence cannot be compared in the current verification context."
	default:
		compareEvolution(&change, observedBase != nil && check.BaseEvidence == 0 || observedHead != nil && check.HeadEvidence == 0)
	}
	return change
}

func manualEvolution(diff *RevisionDiff, criterion ReportCriterion) EvolutionChange {
	change := EvolutionChange{Criterion: criterion.ID, Kind: "manual"}
	var head *ReportManualReview
	for _, review := range criterion.ManualHistory {
		if review.Revision == diff.Head {
			if change.Head == nil || review.Current {
				change.Head = &EvolutionEvidenceRef{review.ID, "#" + review.Anchor, review.Result}
			}
			if review.Current {
				head = &review
			}
		}
	}
	baseCompatible := false
	for _, review := range criterion.ManualHistory {
		if review.Revision != diff.Base {
			continue
		}
		if change.Base == nil {
			change.Base = &EvolutionEvidenceRef{review.ID, "#" + review.Anchor, review.Result}
		}
		if head != nil && review.contextHash == head.contextHash {
			change.Base = &EvolutionEvidenceRef{review.ID, "#" + review.Anchor, review.Result}
			baseCompatible = true
			break
		}
	}
	compareEvolution(&change, change.Head != nil && head == nil || head != nil && change.Base != nil && !baseCompatible)
	return change
}

func compareEvolution(change *EvolutionChange, incompatible bool) {
	switch {
	case incompatible:
		change.State, change.Reason = "INCOMPARABLE", "Recorded evidence cannot be compared in the current verification context."
	case change.Base == nil && change.Head == nil:
		change.State, change.Reason = "MISSING_EVIDENCE", "Neither revision has evidence."
	case change.Base == nil:
		change.State, change.Reason = "MISSING_EVIDENCE", "The base revision has no evidence."
	case change.Head == nil:
		change.State, change.Reason = "MISSING_EVIDENCE", "The head revision has no evidence."
	case change.Base.Result == "PASSED" && change.Head.Result == "FAILED":
		change.State = "REGRESSION"
	case change.Base.Result == "FAILED" && change.Head.Result == "PASSED":
		change.State = "FIXED"
	case change.Base.Result != "PASSED" && change.Base.Result != "FAILED" || change.Head.Result != "PASSED" && change.Head.Result != "FAILED":
		change.State, change.Reason = "INCONCLUSIVE", "At least one outcome is neither a pass nor a failure."
	}
}
