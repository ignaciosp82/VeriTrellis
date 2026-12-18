package project

import (
	"cmp"
	"context"
	"slices"
)

type RequirementHistory struct {
	Requirement string         `json:"requirement"`
	Title       string         `json:"title"`
	Entries     []HistoryEntry `json:"entries"`
}

type HistoryEntry struct {
	ID             int64  `json:"evidence_id"`
	Kind           string `json:"kind"`
	Criterion      string `json:"criterion"`
	Revision       string `json:"revision"`
	Recorded       string `json:"recorded_at"`
	Result         string `json:"result"`
	FailureKind    string `json:"failure_kind,omitempty"`
	PreviousResult string `json:"previous_result,omitempty"`
	Profile        string `json:"profile,omitempty"`
	Selector       string `json:"selector,omitempty"`
	Author         string `json:"author,omitempty"`
	ImportedFrom   string `json:"imported_from,omitempty"`
}

// ReadVerificationHistory reads recorded outcomes independently of the current verification context.
func ReadVerificationHistory(ctx context.Context, root, id string) (RequirementHistory, error) {
	root, cfg, err := verificationConfiguration(root)
	if err != nil {
		return RequirementHistory{}, err
	}
	item, err := readRequirementHistory(ctx, root, cfg.Storage.Database, id, true)
	if err != nil {
		return RequirementHistory{}, err
	}
	history := RequirementHistory{Requirement: item.ID, Title: item.Title, Entries: []HistoryEntry{}}
	for _, criterion := range item.Criteria {
		for _, evidence := range criterion.Evidence {
			history.Entries = append(history.Entries, HistoryEntry{
				ID: evidence.ID, Kind: "automated", Criterion: criterion.ID, Revision: evidence.Revision,
				Recorded: evidence.Recorded, Result: evidence.Result, FailureKind: evidence.FailureKind, Profile: evidence.profile, Selector: evidence.Selector,
				ImportedFrom: evidence.ImportedFrom,
			})
		}
		for _, review := range criterion.ManualEvidence {
			history.Entries = append(history.Entries, HistoryEntry{
				ID: review.ID, Kind: "manual", Criterion: criterion.ID, Revision: review.Revision,
				Recorded: review.Recorded, Result: review.Result, Author: review.Author,
				ImportedFrom: review.ImportedFrom,
			})
		}
	}
	slices.SortFunc(history.Entries, func(a, b HistoryEntry) int {
		return cmp.Or(cmp.Compare(a.Recorded, b.Recorded), cmp.Compare(a.Kind, b.Kind), cmp.Compare(a.ID, b.ID))
	})
	type checkKey struct{ kind, criterion, profile, selector string }
	previous := make(map[checkKey]string)
	for i := range history.Entries {
		entry := &history.Entries[i]
		key := checkKey{entry.Kind, entry.Criterion, entry.Profile, entry.Selector}
		entry.PreviousResult = previous[key]
		previous[key] = entry.Result
	}
	return history, nil
}
