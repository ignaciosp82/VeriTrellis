package project

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"slices"
	"time"
	"unicode/utf8"
)

// historyInvocation carries the project across the admission boundary.
// The graph stores each run under its ID within that project.
type historyInvocation struct {
	ProjectID, ID string
	Run           historyRun
}

func startHistoryRun(project, scope string, selection []historyCheck, attempt int, started time.Time) historyInvocation {
	var id [16]byte
	rand.Read(id[:])
	return historyInvocation{project, hex.EncodeToString(id[:]), historyRun{
		Scope: scope, Selection: slices.Clone(selection), Attempt: attempt, Started: started.UTC(),
	}}
}

func (r historyRun) validTiming() bool {
	return r.Attempt >= 1 && !r.Started.IsZero() && !r.Ended.IsZero() && !r.Ended.Before(r.Started)
}

// index validates terminal facts and returns the tuples eligible for evidence.
func (r historyRun) index(id string, members map[string]bool, mappings versions[historyMapping]) (map[historyCheck]bool, error) {
	if id == "" || !utf8.ValidString(id) || members == nil || !r.validTiming() {
		return nil, fmt.Errorf("invalid history run %q", id)
	}
	selected := make(map[historyCheck]bool, len(r.Selection))
	for _, check := range r.Selection {
		mapping := mappings[check.MappingVersion]
		if mapping.CriterionVersion != check.CriterionVersion || mapping.CaseID != check.CaseID || selected[check] || check.MappingVersion == "" || check.CaseID == "" || !members[check.CriterionVersion] {
			return nil, fmt.Errorf("invalid or duplicate selection in run %q", id)
		}
		selected[check] = true
	}
	return selected, nil
}

// admitRun appends terminal metadata to an already validated, single-owner
// graph. A replay is a no-op. No case outcome is derived from completion.
func (h *historyModel) admitRun(inv historyInvocation) error {
	if inv.ProjectID == "" || inv.ProjectID != h.ProjectID || inv.ID == "" {
		return fmt.Errorf("invalid project or run identity")
	}
	r := inv.Run
	if old, ok := h.Runs[inv.ID]; ok {
		if old.Scope != r.Scope || old.Attempt != r.Attempt || old.Partial != r.Partial ||
			!old.Started.Equal(r.Started) || !old.Ended.Equal(r.Ended) || !slices.Equal(old.Selection, r.Selection) {
			return fmt.Errorf("conflicting history run %q", inv.ID)
		}
		return nil
	}
	scope, ok := h.Scopes[r.Scope]
	if !ok || scope.Revision == "" {
		return fmt.Errorf("unknown scope %q", r.Scope)
	}
	members := make(map[string]bool, len(scope.Members))
	for _, id := range scope.Members {
		members[id] = true
	}
	if _, err := r.index(inv.ID, members, h.Mappings); err != nil {
		return err
	}
	r.Started, r.Ended = r.Started.UTC(), r.Ended.UTC()
	r.Selection = slices.Clone(r.Selection)
	if h.Runs == nil {
		h.Runs = make(map[string]historyRun)
	}
	h.Runs[inv.ID] = r
	return nil
}
