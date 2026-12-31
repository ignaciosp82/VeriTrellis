package project

import (
	"fmt"
	"slices"
	"unicode/utf8"
)

// Each table belongs to a single project and record kind. Values must be
// immutable JSON-compatible facts. Configuration payloads stay outside it.
type versions[T definition] map[string]T

func (v *versions[T]) retain(project string, value T) string {
	id := definitionID(project, value)
	if id == "" {
		return ""
	}
	if *v == nil {
		*v = make(versions[T])
	}
	if old, exists := (*v)[id]; exists {
		if old != value {
			return ""
		}
	} else {
		(*v)[id] = value
	}
	return id
}

func (v versions[T]) intact(project string) bool {
	for id, value := range v {
		if id == "" || id != definitionID(project, value) {
			return false
		}
	}
	return true
}

type requirementVersion struct{ ID, ContentDigest string }
type historyProfile struct{ Name, DefinitionDigest string }
type historyMapping struct {
	CriterionVersion, ProfileVersion, CaseID string
	ManualFingerprint                        string
}
type historyContext struct{ Approval, Portable, Strict string }

func (h historyModel) validateVersions() error {
	if !h.Requirements.intact(h.ProjectID) || !h.Criteria.intact(h.ProjectID) || !h.Profiles.intact(h.ProjectID) || !h.Mappings.intact(h.ProjectID) || !h.Contexts.intact(h.ProjectID) {
		return fmt.Errorf("changed history definition")
	}
	for _, r := range h.Requirements {
		if r.ID == "" || r.ContentDigest == "" {
			return fmt.Errorf("invalid requirement definition")
		}
	}
	for _, p := range h.Profiles {
		if p.Name == "" || p.DefinitionDigest == "" {
			return fmt.Errorf("invalid profile definition")
		}
	}
	for _, m := range h.Mappings {
		if _, ok := h.Criteria[m.CriterionVersion]; !ok {
			return fmt.Errorf("unknown mapped criterion")
		}
		if m.ManualFingerprint != "" {
			if m.ProfileVersion != "" || m.CaseID != "" {
				return fmt.Errorf("mixed manual and automated mapping")
			}
		} else if _, ok := h.Profiles[m.ProfileVersion]; !ok || m.CaseID == "" {
			return fmt.Errorf("invalid automated mapping")
		}
	}
	for _, c := range h.Contexts {
		if c == (historyContext{}) {
			return fmt.Errorf("empty history context")
		}
	}
	return nil
}

func (h historyModel) membership(s historyScope) (map[string]bool, error) {
	members := make(map[string]bool, len(s.Members))
	logical := make(map[[2]string]bool, len(s.Members))
	parents := make(map[string]string)
	for _, member := range s.Members {
		c, ok := h.Criteria[member]
		key := [2]string{c.RequirementID, c.CriterionID}
		if !ok || logical[key] {
			return nil, fmt.Errorf("invalid or duplicate criterion %q", member)
		}
		if old := parents[c.RequirementID]; old != "" && old != c.RequirementVersion {
			return nil, fmt.Errorf("mixed versions of %q", c.RequirementID)
		}
		parents[c.RequirementID] = c.RequirementVersion
		logical[key] = true
		members[member] = true
	}
	return members, nil
}

// recordScope advances the current pointer only on a new import. Replaying a
// historical import must never reactivate a retired criterion.
func (h *historyModel) recordScope(id, revision string, members []string) error {
	if h.ProjectID == "" || id == "" || revision == "" || !utf8.ValidString(revision) {
		return fmt.Errorf("missing import identity")
	}
	ids := slices.Clone(members)
	slices.Sort(ids)
	if old, ok := h.Scopes[id]; ok {
		prior := old.Members
		if !slices.IsSorted(prior) {
			prior = slices.Clone(prior)
			slices.Sort(prior)
		}
		if old.Revision != revision || !slices.Equal(prior, ids) {
			return fmt.Errorf("conflicting import %q", id)
		}
		return nil
	}
	s := historyScope{revision, ids}
	if _, err := h.membership(s); err != nil {
		return err
	}
	if h.Scopes == nil {
		h.Scopes = make(map[string]historyScope)
	}
	h.Scopes[id] = s
	h.CurrentScope = id
	return nil
}

// matchesEvidence compares resolved facts in a validated graph. The caller
// checks source freshness, authorization and local execution availability.
func (h historyModel) matchesEvidence(uid, revision, mapping string, current historyContext, mode string) bool {
	link, ok := h.Evidence[uid]
	if !ok || revision == "" || link.MappingVersion != mapping {
		return false
	}
	run := h.Processes[h.Results[link.ResultID].ProcessID].RunID
	if h.Scopes[h.Runs[run].Scope].Revision != revision {
		return false
	}
	saved := h.Contexts[link.ContextVersion]
	if !link.Imported {
		return saved.Approval != "" && saved.Approval == current.Approval
	}
	switch mode {
	case matchPortable:
		return saved.Portable != "" && saved.Portable == current.Portable
	case matchStrict:
		return saved.Strict != "" && saved.Strict == current.Strict
	default:
		return false
	}
}

func (h historyModel) matchesReview(id, revision, mapping string) bool {
	review, ok := h.Reviews[id]
	return ok && revision != "" && review.MappingVersion == mapping && h.Scopes[review.Scope].Revision == revision
}
