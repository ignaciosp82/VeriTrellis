package project

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"

	"veritrellis/internal/requirements"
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
		digests = append(digests, plan.batchDigest())
	}
	return fingerprint(struct {
		Mode, Revision string
		Digests        []string
		Excluded       []BatchCheck
	}{"all", batch.Revision, digests, batch.Excluded})
}

// verificationSnapshot is the project state that plans are prepared from:
// the clean commit, the active imported criteria with their mapped tests, the
// parsed requirement sources and the resolved profiles. A batch loads it once
// instead of re-reading the whole project for every criterion.
type verificationSnapshot struct {
	root     string
	cfg      configuration
	revision string
	details  []RequirementDetails
	byID     map[string]int
	sources  []requirements.Requirement
	profiles map[string]profileResolution
	env      []string
}

type profileResolution struct {
	profile resolvedProfile
	err     error
}

func loadVerificationSnapshot(ctx context.Context, root string) (*verificationSnapshot, error) {
	root, cfg, err := verificationConfiguration(root)
	if err != nil {
		return nil, err
	}
	revision, err := cleanRevision(ctx, root, cfg.Storage.Database)
	if err != nil {
		return nil, err
	}
	details, err := readActiveRequirements(ctx, root, cfg.Storage.Database)
	if err != nil {
		return nil, err
	}
	mappings, err := loadMappings(root, cfg.Paths.Mappings)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]int, len(details))
	for i := range details {
		if err := attachTestLinks(mappings, &details[i]); err != nil {
			return nil, err
		}
		byID[details[i].ID] = i
	}
	sources, err := scanRequirements(root, cfg.Paths.Specifications, cfg.Paths.Importer)
	if err != nil {
		return nil, err
	}
	return &verificationSnapshot{root: root, cfg: cfg, revision: revision, details: details, byID: byID,
		sources: sources, profiles: make(map[string]profileResolution), env: verificationEnvironment()}, nil
}

func (snapshot *verificationSnapshot) profile(ctx context.Context, name string) (resolvedProfile, error) {
	resolution, ok := snapshot.profiles[name]
	if !ok {
		resolution.profile, resolution.err = resolveProfile(ctx, snapshot.cfg, name)
		snapshot.profiles[name] = resolution
	}
	return resolution.profile, resolution.err
}

// profileNames lists the configured profiles in a stable order.
func (snapshot *verificationSnapshot) profileNames() []string {
	return slices.Sorted(maps.Keys(snapshot.cfg.Profiles))
}

// plan prepares one check from the snapshot as PrepareVerification would.
func (snapshot *verificationSnapshot) plan(ctx context.Context, requirementID, criterionID, profileName string) (VerificationPlan, error) {
	profile, err := snapshot.profile(ctx, profileName)
	if err != nil {
		return VerificationPlan{}, err
	}
	index, ok := snapshot.byID[requirementID]
	if !ok {
		return VerificationPlan{}, fmt.Errorf("unknown requirement %q", requirementID)
	}
	details := snapshot.details[index]
	position := slices.IndexFunc(details.Criteria, func(item CriterionDetails) bool { return item.ID == criterionID })
	if position < 0 {
		return VerificationPlan{}, fmt.Errorf("unknown criterion %q for requirement %q", criterionID, requirementID)
	}
	criterion := details.Criteria[position]
	if !matchesSource(snapshot.sources, details, criterion) {
		return VerificationPlan{}, errors.New("the imported criterion differs from its source; apply the requirements import again")
	}
	return buildVerificationPlan(snapshot.root, snapshot.revision, snapshot.cfg.Storage.Database, details, criterion, profileName, profile, snapshot.env)
}

// PrepareAllVerification resolves the current snapshot without executing any checks.
func PrepareAllVerification(ctx context.Context, root string) (VerificationBatch, error) {
	snapshot, err := loadVerificationSnapshot(ctx, root)
	if err != nil {
		return VerificationBatch{}, err
	}
	cfg, revision := snapshot.cfg, snapshot.revision
	batch := VerificationBatch{Revision: revision, Excluded: []BatchCheck{}, Blocked: []BatchCheck{}}
	profiles := cfg.profilesBySelector()
	for _, item := range snapshot.details {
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
				if reason := cfg.selectionIssues[selector]; reason != "" {
					scope.Reason = reason
					batch.Blocked = append(batch.Blocked, scope)
					continue
				}
				names := profiles[selector]
				if len(names) == 0 {
					scope.Reason = cfg.unsupported(selector)
					batch.Excluded = append(batch.Excluded, scope)
				}
				for _, name := range names {
					check := scope
					check.Profile = name
					if !matchesSource(snapshot.sources, item, criterion) {
						check.Reason = "reimport the changed criterion before verification"
					} else if profile, err := snapshot.profile(ctx, name); err != nil {
						check.Reason = err.Error()
					} else {
						plan, err := buildVerificationPlan(snapshot.root, revision, cfg.Storage.Database, item, criterion, name, profile, snapshot.env)
						if err != nil {
							return VerificationBatch{}, err
						}
						batch.Plans = append(batch.Plans, plan)
						continue
					}
					batch.Blocked = append(batch.Blocked, check)
				}
			}
		}
	}
	if current, err := cleanRevision(ctx, snapshot.root, cfg.Storage.Database); err != nil || current != revision {
		return VerificationBatch{}, errors.New("Git worktree changed during batch planning; retry")
	}
	return batch, nil
}
