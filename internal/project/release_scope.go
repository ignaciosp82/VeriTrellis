package project

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"veritrellis/internal/requirements"
)

// ReleaseScopeChange documents passing checks outside the regression comparison.
type ReleaseScopeChange struct {
	Requirement string `json:"requirement"`
	EvolutionChange
}

type releaseCriterion struct {
	item      RequirementDetails
	criterion CriterionDetails
}

// Partition a private policy report. Return proven changes for the release
// assessment and leave every unresolved comparison in the gate input.
func separateVerifiedScope(ctx context.Context, root string, cfg configuration, items []RequirementDetails, membership map[trendKey]bool, report *VerificationReport) ([]ReleaseScopeChange, error) {
	changes := []ReleaseScopeChange{}
	if membership == nil || report.Evolution == nil || len(report.Evolution.Requirements) == 0 {
		return changes, nil
	}
	docs, err := loadMappings(root, cfg.Paths.Mappings)
	if err != nil {
		return nil, err
	}
	index := map[[2]string]releaseCriterion{}
	for _, item := range items {
		if strings.HasPrefix(item.ID, localPrefix) {
			continue
		}
		if err := attachTestLinks(docs, &item); err != nil {
			return nil, err
		}
		for _, criterion := range item.Criteria {
			if !strings.HasPrefix(criterion.ID, localPrefix) {
				index[[2]string{item.ID, criterion.ID}] = releaseCriterion{item, criterion}
			}
		}
	}
	passing := map[int64]bool{}
	for _, check := range report.Comparison.Checks {
		if check.State == "PASSED" && check.HeadEvidence != 0 {
			passing[check.HeadEvidence] = true
		}
	}
	base := report.Comparison.Base
	sources := map[string][]requirements.Requirement{}
	env := verificationEnvironment()
	classify := func(id string, c EvolutionChange) string {
		if c.Kind != "automated" || c.Head == nil || !passing[c.Head.ID] || c.Head.Result != "PASSED" {
			return ""
		}
		row, ok := index[[2]string{id, c.Criterion}]
		if !ok {
			return ""
		}
		present := membership[trendKey{row.item.rowID, row.criterion.rowID}]
		if !present && c.State == "MISSING_EVIDENCE" && c.Base == nil {
			return "ADDED"
		}
		if !present || c.State != "INCOMPARABLE" || c.Base == nil || c.Base.Result != "PASSED" {
			return ""
		}
		source := row.item.Source
		original, loaded := sources[source]
		if !loaded {
			original = baseDefinitions(ctx, root, base, source, cfg)
			sources[source] = original
		}
		for _, r := range original {
			if r.ExternalID != id {
				continue
			}
			for _, prior := range r.Criteria {
				if prior.ExternalID != c.Criterion {
					continue
				}
				old := row.criterion
				if prior.Title == old.Title && prior.Body == old.Body {
					return ""
				}
				old.Title, old.Body = prior.Title, prior.Body
				profile, err := resolveProfile(ctx, cfg, c.Profile)
				if err != nil {
					return ""
				}
				plan, err := buildVerificationPlan(root, base, cfg.Storage.Database, row.item, old, c.Profile, profile, env)
				if err != nil {
					return ""
				}
				// The historical result must match with only the criterion text restored.
				record, _ := latestComparable(old.Evidence, plan, cfg.Profiles[c.Profile], cfg.matchMode())
				if record.ID == c.Base.ID && record.Result == "PASSED" {
					return "REVISED"
				}
				return ""
			}
		}
		return ""
	}
	remaining := &ReportEvolution{Base: base, Head: report.Revision, Counts: map[string]int{}}
	for _, group := range report.Evolution.Requirements {
		var keep []EvolutionChange
		for _, c := range group.Changes {
			if state := classify(group.ID, c); state != "" {
				c.State, c.Reason = state, ""
				changes = append(changes, ReleaseScopeChange{group.ID, c})
				continue
			}
			keep = append(keep, c)
			remaining.Counts[c.State]++
		}
		if len(keep) > 0 {
			group.Changes = keep
			remaining.Requirements = append(remaining.Requirements, group)
		}
	}
	report.Evolution = remaining
	return changes, nil
}

// Parse one committed document using the configured importer. Never check out
// the base or run its code. An unreadable source leaves the comparison open.
func baseDefinitions(ctx context.Context, root, base, source string, cfg configuration) []requirements.Requirement {
	if !filepath.IsLocal(source) {
		return nil
	}
	data, err := readGitBlob(ctx, root, base+":"+source, 16<<20)
	if err != nil {
		return nil
	}
	scratch, err := os.MkdirTemp("", "vt-release-")
	if err != nil {
		return nil
	}
	defer os.RemoveAll(scratch)
	file := filepath.Join(scratch, filepath.FromSlash(source))
	if os.MkdirAll(filepath.Dir(file), 0700) != nil || os.WriteFile(file, data, 0600) != nil {
		return nil
	}
	items, err := scanRequirements(scratch, cfg.Paths.Specifications, cfg.Paths.Importer)
	if err != nil {
		return nil
	}
	return items
}
