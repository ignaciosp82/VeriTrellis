package project

import (
	"context"
	"database/sql"
	"errors"
	"slices"
)

const (
	stateVerified          = "VERIFIED"
	stateFailed            = "FAILED"
	statePending           = "PENDING"
	statePartiallyVerified = "PARTIALLY_VERIFIED"
	stateNeedsReview       = "NEEDS_REVIEW"
)

type Status struct {
	Revision          string              `json:"revision,omitempty"`
	ContextIssue      string              `json:"context_issue,omitempty"`
	EvidenceIssue     string              `json:"evidence_issue,omitempty"`
	Requirements      []RequirementStatus `json:"requirements"`
	RequirementCounts map[string]int      `json:"requirement_counts"`
	CriterionCounts   map[string]int      `json:"criterion_counts"`
}

type RequirementStatus struct {
	ID       string            `json:"id"`
	Title    string            `json:"title"`
	State    string            `json:"state"`
	Criteria []CriterionStatus `json:"criteria"`
	Files    []string          `json:"files,omitempty"`
	Tasks    []TaskLink        `json:"tasks,omitempty"`
}

type CriterionStatus struct {
	ID           string          `json:"id"`
	Title        string          `json:"title"`
	State        string          `json:"state"`
	Checks       []CheckStatus   `json:"checks"`
	Manual       bool            `json:"manual"`
	ManualReview *ManualEvidence `json:"manual_review,omitempty"`
	Files        []string        `json:"files,omitempty"`
	Tasks        []TaskLink      `json:"tasks,omitempty"`
}

type CheckStatus struct {
	Selector string            `json:"selector"`
	State    string            `json:"state"`
	Evidence []CurrentEvidence `json:"evidence"`
}

type CurrentEvidence struct {
	ID           int64  `json:"id"`
	Profile      string `json:"profile"`
	Result       string `json:"result"`
	FailureKind  string `json:"failure_kind,omitempty"`
	ImportedFrom string `json:"imported_from,omitempty"`
}

// ProjectStatus evaluates persisted evidence without executing verification profiles.
func ProjectStatus(ctx context.Context, root string) (Status, error) {
	return projectStatus(ctx, root, true)
}

// ReadOnlyStatus evaluates evidence without probing external execution services.
func ReadOnlyStatus(ctx context.Context, root string) (Status, error) {
	return projectStatus(ctx, root, false)
}

func projectStatus(ctx context.Context, root string, probeDocker bool) (Status, error) {
	root, cfg, err := verificationConfiguration(root)
	if err != nil {
		return Status{}, err
	}
	items, err := readProjectRequirements(ctx, root, cfg.Storage.Database)
	if err != nil {
		return Status{}, err
	}
	return evaluateProjectStatus(ctx, root, cfg, items, probeDocker)
}

func evaluateProjectStatus(ctx context.Context, root string, cfg configuration, items []RequirementDetails, probeDocker bool) (Status, error) {
	docs, err := loadMappings(root, cfg.Paths.Mappings)
	if err != nil {
		return Status{}, err
	}
	status := Status{
		Requirements:      make([]RequirementStatus, 0, len(items)),
		RequirementCounts: map[string]int{stateVerified: 0, stateFailed: 0, statePartiallyVerified: 0, stateNeedsReview: 0},
		CriterionCounts:   map[string]int{stateVerified: 0, stateFailed: 0, statePending: 0},
	}
	status.Revision, err = cleanRevision(ctx, root, cfg.Storage.Database)
	if err != nil {
		status.ContextIssue = err.Error()
	}
	sources, err := scanRequirements(root, cfg.Paths.Specifications, cfg.Paths.Importer)
	if err != nil {
		return Status{}, err
	}
	env := verificationEnvironment()
	profiles := make(map[string]resolvedProfile)
	for _, item := range items {
		item.Criteria = slices.Clone(item.Criteria)
		if err := attachTestLinks(docs, &item); err != nil {
			return Status{}, err
		}
		current := func(criterion CriterionDetails, evidence HistoricalEvidence) bool {
			if status.Revision == "" || evidence.Revision != status.Revision || !matchesSource(sources, item, criterion) {
				return false
			}
			if cfg.Security.ExecutionMode == "docker" && !probeDocker {
				status.EvidenceIssue = "Docker evidence freshness requires the execution context check in vt status"
				return false
			}
			profile, loaded := profiles[evidence.profile]
			if !loaded {
				profile, _ = resolveProfile(ctx, cfg, evidence.profile)
				profiles[evidence.profile] = profile
			}
			if len(profile.command) == 0 && evidence.ImportedFrom != "" && cfg.matchMode() == matchPortable {
				// Portable evidence does not depend on the local executable.
				profile, _ = declaredProfile(cfg, evidence.profile)
			}
			if len(profile.command) == 0 || profile.Selector != evidence.Selector {
				return false
			}
			plan, err := buildVerificationPlan(root, status.Revision, cfg.Storage.Database, item, criterion, evidence.profile, profile, env)
			return err == nil && evidence.matchesPlan(plan, cfg.Profiles[evidence.profile], cfg.matchMode())
		}
		currentManual := func(criterion CriterionDetails, evidence ManualEvidence) bool {
			return status.Revision != "" && evidence.Revision == status.Revision &&
				evidence.contextHash == manualFingerprint(item, criterion) && matchesSource(sources, item, criterion)
		}
		evaluated := evaluateRequirement(item, current, currentManual)
		status.Requirements = append(status.Requirements, evaluated)
		status.RequirementCounts[evaluated.State]++
		for _, criterion := range evaluated.Criteria {
			status.CriterionCounts[criterion.State]++
		}
	}
	if status.Revision != "" {
		current, err := cleanRevision(ctx, root, cfg.Storage.Database)
		if err != nil || current != status.Revision {
			return Status{}, errors.New("Git worktree changed during status evaluation; retry vt status")
		}
	}
	return status, nil
}

func evaluateRequirement(item RequirementDetails, current func(CriterionDetails, HistoricalEvidence) bool,
	currentManual func(CriterionDetails, ManualEvidence) bool) RequirementStatus {
	result := RequirementStatus{ID: item.ID, Title: item.Title, State: stateNeedsReview,
		Files: item.Files, Tasks: item.Tasks, Criteria: make([]CriterionStatus, 0, len(item.Criteria))}
	verified, failed := 0, false
	for _, criterion := range item.Criteria {
		outcome := evaluateCriterion(criterion, current, currentManual)
		result.Criteria = append(result.Criteria, outcome)
		if outcome.State == stateVerified {
			verified++
		}
		failed = failed || outcome.State == stateFailed
	}
	switch {
	case failed:
		result.State = stateFailed
	case verified > 0 && verified == len(item.Criteria):
		result.State = stateVerified
	case verified > 0:
		result.State = statePartiallyVerified
	}
	return result
}

func evaluateCriterion(criterion CriterionDetails, current func(CriterionDetails, HistoricalEvidence) bool,
	currentManual func(CriterionDetails, ManualEvidence) bool) CriterionStatus {
	result := CriterionStatus{ID: criterion.ID, Title: criterion.Title, State: statePending,
		Files: criterion.Files, Tasks: criterion.Tasks, Checks: []CheckStatus{}}
	if len(criterion.ManualSources) > 0 {
		result.Manual = true
		for _, evidence := range criterion.ManualEvidence {
			if currentManual(criterion, evidence) {
				result.ManualReview = &evidence
				result.State = stateFailed
				if evidence.Result == "PASSED" {
					result.State = stateVerified
				}
				break
			}
		}
		return result
	}
	seen := make(map[string]bool)
	for _, link := range criterion.Tests {
		if seen[link.Selector] {
			continue
		}
		seen[link.Selector] = true
		check := CheckStatus{Selector: link.Selector, State: statePending, Evidence: []CurrentEvidence{}}
		for _, evidence := range criterion.Evidence {
			if evidence.Selector != link.Selector ||
				slices.ContainsFunc(check.Evidence, func(prior CurrentEvidence) bool { return prior.Profile == evidence.profile }) ||
				!current(criterion, evidence) {
				continue
			}
			check.Evidence = append(check.Evidence, CurrentEvidence{evidence.ID, evidence.profile, evidence.Result, evidence.FailureKind, evidence.ImportedFrom})
		}
		// A test can run under several profiles. A pass under one of them does not
		// answer for another whose latest attempt timed out, errored or was skipped.
		has := func(match func(string) bool) bool {
			return slices.ContainsFunc(check.Evidence, func(evidence CurrentEvidence) bool { return match(evidence.Result) })
		}
		switch {
		case has(func(outcome string) bool { return outcome == "FAILED" }):
			check.State = stateFailed
		case len(check.Evidence) > 0 && !has(func(outcome string) bool { return outcome != "PASSED" }):
			check.State = stateVerified
		}
		result.Checks = append(result.Checks, check)
	}
	if slices.ContainsFunc(result.Checks, func(check CheckStatus) bool { return check.State == stateFailed }) {
		result.State = stateFailed
	} else if len(result.Checks) > 0 && !slices.ContainsFunc(result.Checks, func(check CheckStatus) bool { return check.State != stateVerified }) {
		result.State = stateVerified
	}
	return result
}

func readProjectRequirements(ctx context.Context, root, database string) ([]RequirementDetails, error) {
	return readCheckedRequirements(ctx, root, database, false, nil, nil)
}

// Run the optional scope check in the same read transaction as the evidence lookup.
// With revisions, only evidence recorded at those revisions is read.
func readCheckedRequirements(ctx context.Context, root, database string, includeRetired bool, revisions []string, check func(*sql.Conn, int) error) ([]RequirementDetails, error) {
	db, err := openReadOnlyDatabase(root, database)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	var items []RequirementDetails
	err = databaseTransaction(ctx, db, false, func(conn *sql.Conn) error {
		version, err := databaseVersion(ctx, conn, false)
		if err != nil {
			return err
		}
		if check != nil {
			if err := check(conn, version); err != nil {
				return err
			}
		}
		if version < 2 {
			return nil
		}
		items, err = readRequirementList(ctx, conn, version >= 6 && !includeRetired)
		if err != nil {
			return err
		}
		var criteria []*CriterionDetails
		for i := range items {
			for j := range items[i].Criteria {
				criteria = append(criteria, &items[i].Criteria[j])
			}
		}
		return readHistories(ctx, conn, version, criteria, revisions...)
	})
	return items, err
}

// readActiveRequirements reads the active requirements and criteria without
// their evidence history, which verification planning does not need.
func readActiveRequirements(ctx context.Context, root, database string) ([]RequirementDetails, error) {
	db, err := openReadOnlyDatabase(root, database)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	var items []RequirementDetails
	err = databaseTransaction(ctx, db, false, func(conn *sql.Conn) error {
		version, err := databaseVersion(ctx, conn, false)
		if err != nil || version < 2 {
			return err
		}
		items, err = readRequirementList(ctx, conn, version >= 6)
		return err
	})
	return items, err
}

func readRequirementList(ctx context.Context, conn *sql.Conn, activeOnly bool) ([]RequirementDetails, error) {
	rows, err := conn.QueryContext(ctx, `
		SELECT coalesce(external_id, 'local:' || id) FROM requirement WHERE 1=1`+activeFilter(activeOnly)+` ORDER BY source, line, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	var items []RequirementDetails
	for _, id := range ids {
		item, err := readRequirement(ctx, conn, id, activeOnly)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}
