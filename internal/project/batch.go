package project

import (
	"context"
	"errors"
	"maps"
	"slices"
)

type BatchCheck struct {
	Requirement string `json:"requirement"`
	Criterion   string `json:"criterion"`
	Selector    string `json:"selector,omitempty"`
	Profile     string `json:"profile,omitempty"`
	Reason      string `json:"reason"`
}

type VerificationBatch struct {
	Revision string
	Plans    []VerificationPlan
	Excluded []BatchCheck
	Blocked  []BatchCheck
}

func (batch VerificationBatch) Approval() string {
	if len(batch.Plans) == 0 || len(batch.Blocked) != 0 {
		return ""
	}
	digests := make([]string, 0, len(batch.Plans))
	for _, plan := range batch.Plans {
		digests = append(digests, plan.Approval)
	}
	return fingerprint(struct {
		Mode, Revision string
		Digests        []string
		Excluded       []BatchCheck
	}{"all", batch.Revision, digests, batch.Excluded})
}

// PrepareAllVerification resolves the current snapshot without executing any checks.
func PrepareAllVerification(ctx context.Context, root string) (VerificationBatch, error) {
	root, cfg, err := verificationConfiguration(root)
	if err != nil {
		return VerificationBatch{}, err
	}
	revision, err := cleanRevision(ctx, root, cfg.Storage.Database)
	if err != nil {
		return VerificationBatch{}, err
	}
	details, err := readProjectRequirements(ctx, root, cfg.Storage.Database)
	if err != nil {
		return VerificationBatch{}, err
	}
	mappings, err := loadMappings(root, cfg.Paths.Mappings)
	if err != nil {
		return VerificationBatch{}, err
	}
	sources, err := scanRequirements(root, cfg.Paths.Specifications, cfg.Paths.Importer)
	if err != nil {
		return VerificationBatch{}, err
	}
	batch := VerificationBatch{Revision: revision, Excluded: []BatchCheck{}, Blocked: []BatchCheck{}}
	profiles := make(map[string][]string)
	for _, name := range slices.Sorted(maps.Keys(cfg.Profiles)) {
		selector := cfg.Profiles[name].Selector
		profiles[selector] = append(profiles[selector], name)
	}
	resolved := make(map[string]resolvedProfile)
	profileErrors := make(map[string]error)
	env := verificationEnvironment()
	for _, item := range details {
		if err := attachTestLinks(mappings, &item); err != nil {
			return VerificationBatch{}, err
		}
		for _, criterion := range item.Criteria {
			scope := BatchCheck{Requirement: item.ID, Criterion: criterion.ID}
			if len(criterion.ManualSources) != 0 {
				scope.Reason = "manual review"
				batch.Excluded = append(batch.Excluded, scope)
				continue
			}
			if len(criterion.Tests) == 0 {
				scope.Reason = "no mapped tests"
				batch.Excluded = append(batch.Excluded, scope)
				continue
			}
			selectors := make(map[string]bool)
			for _, link := range criterion.Tests {
				selectors[link.Selector] = true
			}
			for _, selector := range slices.Sorted(maps.Keys(selectors)) {
				scope.Selector = selector
				names := profiles[selector]
				if len(names) == 0 {
					scope.Reason = "no configured profile"
					batch.Excluded = append(batch.Excluded, scope)
				}
				for _, name := range names {
					check := scope
					check.Profile = name
					if !matchesSource(sources, item, criterion) {
						check.Reason = "reimport the changed criterion before verification"
					} else {
						profile, ok := resolved[name]
						if !ok {
							profile, err = resolveProfile(ctx, cfg, name)
							resolved[name], profileErrors[name] = profile, err
						}
						if err := profileErrors[name]; err != nil {
							check.Reason = err.Error()
						} else {
							plan, err := buildVerificationPlan(root, revision, cfg.Storage.Database, item, criterion, name, profile, env)
							if err != nil {
								return VerificationBatch{}, err
							}
							batch.Plans = append(batch.Plans, plan)
							continue
						}
					}
					batch.Blocked = append(batch.Blocked, check)
				}
			}
		}
	}
	if current, err := cleanRevision(ctx, root, cfg.Storage.Database); err != nil || current != revision {
		return VerificationBatch{}, errors.New("Git worktree changed during batch planning; retry")
	}
	return batch, nil
}
