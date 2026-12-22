package project

import (
	"context"
	"errors"
	"path/filepath"
)

type VerificationReport struct {
	Project         string              `json:"project"`
	Revision        string              `json:"revision,omitempty"`
	ContextIssue    string              `json:"context_issue,omitempty"`
	Summary         ReportSummary       `json:"summary"`
	Requirements    []ReportRequirement `json:"requirements"`
	Comparison      *RevisionDiff       `json:"comparison,omitempty"`
	ComparisonIssue string              `json:"comparison_issue,omitempty"`
	Evolution       *ReportEvolution    `json:"evolution,omitempty"`
	Actions         []string            `json:"actions"`
}

type ReportSummary struct {
	DirectTestCriteria       int            `json:"direct_test_criteria"`
	MixedSupportCriteria     int            `json:"mixed_support_criteria"`
	ExternalOrManualCriteria int            `json:"external_or_manual_criteria"`
	EvidenceTypes            map[string]int `json:"current_evidence_types"`
	RequirementStates        map[string]int `json:"requirement_states"`
	CriterionStates          map[string]int `json:"criterion_states"`
	AutomatedCriteria        int            `json:"automated_criteria"`
	MappedCriteria           int            `json:"mapped_criteria"`
	ManualCriteria           int            `json:"manual_criteria"`
	CurrentTestOutcomes      map[string]int `json:"current_test_outcomes"`
	AutomatedEvidence        int            `json:"automated_evidence"`
	ManualEvidence           int            `json:"manual_evidence"`
	LastEvidence             string         `json:"last_evidence,omitempty"`
	ConfirmedRegressions     int            `json:"confirmed_regressions"`
	BlockedChecks            int            `json:"blocked_checks"`
	// DependencyScans summarizes the current dependency evidence by target.
	DependencyScans DependencyScanSummary `json:"dependency_scans"`
	// MutationScores summarizes the current mutation testing evidence by target.
	MutationScores MutationScoreSummary `json:"mutation_scores"`
}

// DependencyScanSummary counts the targets checked by native scanner profiles
// at the report revision. A target mapped to several criteria counts once,
// with its worst state: violating, then incomplete, then compliant.
type DependencyScanSummary struct {
	Lockfiles int `json:"lockfiles"`
	Modules   int `json:"modules"`
	// Compliant targets have a current complete scan with no violation.
	Compliant int `json:"compliant"`
	// Violating targets have a confirmed policy violation.
	Violating int `json:"violating"`
	// Incomplete targets have no current scan or only one that could not be
	// judged.
	Incomplete int `json:"incomplete"`
	// Violations adds up the violating findings of each violating target.
	Violations int `json:"violations"`
}

type ReportRequirement struct {
	Body     string            `json:"body,omitempty"`
	ID       string            `json:"id"`
	Title    string            `json:"title"`
	State    string            `json:"state"`
	Source   string            `json:"source"`
	Line     int               `json:"line"`
	Criteria []ReportCriterion `json:"criteria"`
	Files    []string          `json:"files,omitempty"`
	Tasks    []TaskLink        `json:"tasks,omitempty"`
}

type ReportCriterion struct {
	CriterionStatus
	Body           string               `json:"body,omitempty"`
	MissingProfile bool                 `json:"missing_profile,omitempty"`
	Line           int                  `json:"line"`
	Evidence       []ReportEvidence     `json:"evidence_history"`
	ManualHistory  []ReportManualReview `json:"manual_history"`
}

type ReportEvidence struct {
	EvidenceClassification
	ID     int64  `json:"id"`
	Anchor string `json:"anchor"`
	Result string `json:"result"`
	// FailureKind is the JUnit element behind a FAILED case: failure or error.
	FailureKind string `json:"failure_kind,omitempty"`
	Revision    string `json:"revision"`
	Selector    string `json:"selector"`
	Profile     string `json:"profile"`
	RecordedAt  string `json:"recorded_at"`
	DurationMS  int64  `json:"duration_ms"`
	ExitCode    *int   `json:"exit_code,omitempty"`
	Current     bool   `json:"current"`
	// ImportedFrom names the trusted signer and bundle of imported evidence.
	ImportedFrom string `json:"imported_from,omitempty"`
	// Scan is the normalized dependency scan behind native scanner evidence.
	Scan *ScanSummary `json:"scan,omitempty"`
	// Mutation is the normalized report behind mutation testing evidence.
	Mutation *MutationSummary `json:"mutation,omitempty"`
}

type ReportManualReview struct {
	EvidenceClassification
	ManualEvidence
	Anchor  string `json:"anchor"`
	Current bool   `json:"current"`
}

// GenerateReport reads the verification database once for both views.
func GenerateReport(ctx context.Context, root, base string) (VerificationReport, error) {
	root, cfg, err := verificationConfiguration(root)
	if err != nil {
		return VerificationReport{}, err
	}
	items, err := readProjectRequirements(ctx, root, cfg.Storage.Database)
	if err != nil {
		return VerificationReport{}, err
	}
	return reportFromRequirements(ctx, root, base, cfg, items)
}

func reportFromRequirements(ctx context.Context, root, base string, cfg configuration, items []RequirementDetails) (VerificationReport, error) {
	status, err := evaluateProjectStatus(ctx, root, cfg, items, true)
	if err != nil {
		return VerificationReport{}, err
	}
	report := VerificationReport{
		Project: cfg.Project.Name, Revision: status.Revision, ContextIssue: status.ContextIssue,
		Requirements: make([]ReportRequirement, 0, len(items)), Actions: []string{},
		Summary: ReportSummary{RequirementStates: status.RequirementCounts, CriterionStates: status.CriterionCounts, EvidenceTypes: map[string]int{},
			CurrentTestOutcomes: map[string]int{"PASSED": 0, "FAILED": 0, "SKIPPED": 0, "ERROR": 0, "TIMEOUT": 0}},
	}
	if report.Project == "" {
		report.Project = filepath.Base(root)
	}
	if status.Revision == "" {
		report.ComparisonIssue = status.ContextIssue
	} else {
		comparison, err := compareRevisions(ctx, root, base, cfg, items, true)
		switch {
		case err != nil && base != "":
			return VerificationReport{}, err
		case err != nil:
			report.ComparisonIssue = err.Error()
		case comparison.Head != status.Revision:
			return VerificationReport{}, errors.New("Git worktree changed during report generation; retry")
		default:
			report.Comparison = &comparison
			for _, check := range comparison.Checks {
				if check.State == "REGRESSION" {
					report.Summary.ConfirmedRegressions++
				}
				if check.State == "BLOCKED" {
					report.Summary.BlockedChecks++
				}
			}
		}
		if current, err := cleanRevision(ctx, root, cfg.Storage.Database); err != nil || current != status.Revision {
			return VerificationReport{}, errors.New("Git worktree changed during report generation; retry")
		}
	}
	var pendingManual bool
	configured := make(map[string]bool)
	scanned := make(map[scanTarget]bool)
	mutated := make(map[string]bool)
	for _, profile := range cfg.Profiles {
		configured[profile.Selector] = true
		if isScanner(profile.ResultFormat) {
			scanned[scanTarget{profile.ResultFormat, profile.Selector}] = true
		}
		if profile.ResultFormat == mutationFormat {
			mutated[profile.Selector] = true
		}
	}
	scans := make(map[scanTarget]targetScan)
	mutations := make(map[string]targetMutation)
	for i, requirement := range status.Requirements {
		item := items[i]
		row := ReportRequirement{ID: requirement.ID, Title: requirement.Title, State: requirement.State,
			Files: requirement.Files, Tasks: requirement.Tasks,
			Body: item.Body, Source: item.Source, Line: item.Line, Criteria: make([]ReportCriterion, 0, len(requirement.Criteria))}
		for j, criterion := range requirement.Criteria {
			details := item.Criteria[j]
			entry := reportCriterion(&report.Summary, criterion, details, report.Revision)
			for _, check := range criterion.Checks {
				if !configured[check.Selector] {
					entry.MissingProfile = true
				}
				for _, scanner := range []string{"osv-scanner", "govulncheck"} {
					target := scanTarget{scanner, check.Selector}
					if state, ok := scanCheck(check, entry.Evidence, scanner, scanned[target]); ok {
						scans[target] = scans[target].worst(state)
					}
				}
				if state, ok := mutationCheck(check, entry.Evidence, mutated[check.Selector]); ok {
					if known, seen := mutations[check.Selector]; seen {
						state = known.worst(state)
					}
					mutations[check.Selector] = state
				}
			}
			row.Criteria = append(row.Criteria, entry)
			pendingManual = pendingManual || criterion.Manual && criterion.State == statePending
		}
		report.Requirements = append(report.Requirements, row)
	}
	report.Summary.DependencyScans = summarizeScans(scans)
	report.Summary.MutationScores = summarizeMutations(mutations)
	if report.Comparison != nil {
		report.Evolution = summarizeEvolution(report.Comparison, report.Requirements)
	}
	if report.Summary.ConfirmedRegressions > 0 {
		report.Actions = append(report.Actions, "Review confirmed regressions and their base and head evidence.")
	}
	if report.Summary.BlockedChecks > 0 {
		report.Actions = append(report.Actions, "Resolve blocked verification profiles.")
	}
	if report.Summary.AutomatedCriteria > report.Summary.MappedCriteria {
		report.Actions = append(report.Actions, "Map tests to automated criteria that have no links.")
	}
	if pendingManual {
		report.Actions = append(report.Actions, "Complete pending manual reviews for the current revision.")
	}
	return report, nil
}

type scanTarget struct{ scanner, selector string }

// targetScan is the state of one scanned target: 0 compliant,
// 1 incomplete, 2 violating.
type targetScan struct{ rank, violations int }

func (a targetScan) worst(b targetScan) targetScan {
	if b.rank > a.rank {
		return b
	}
	if b.rank == a.rank && b.violations > a.violations {
		a.violations = b.violations
	}
	return a
}

// scanCheck classifies a check as a dependency scan when a native scanner
// profile handles its selector or it has current scan evidence. Only a current
// complete scan decides compliance; anything else is incomplete.
func scanCheck(check CheckStatus, evidence []ReportEvidence, scanner string, profile bool) (targetScan, bool) {
	state := targetScan{rank: 1}
	found, passed := false, false
	for _, item := range evidence {
		if !item.Current || item.Scan == nil || item.Scan.Scanner != scanner || item.Selector != check.Selector {
			continue
		}
		found = true
		switch {
		case item.Result == "FAILED" && item.Scan.Error == "" && item.Scan.Violations > 0:
			state = state.worst(targetScan{rank: 2, violations: item.Scan.Violations})
		case item.Result == "PASSED" && item.Scan.Error == "":
			passed = true
		}
	}
	if !found && !profile {
		return targetScan{}, false
	}
	if state.rank < 2 && passed && check.State == stateVerified {
		state = targetScan{}
	}
	return state, true
}

func summarizeScans(scans map[scanTarget]targetScan) DependencyScanSummary {
	var summary DependencyScanSummary
	for target, scan := range scans {
		if target.scanner == "govulncheck" {
			summary.Modules++
		} else {
			summary.Lockfiles++
		}
		switch scan.rank {
		case 0:
			summary.Compliant++
		case 1:
			summary.Incomplete++
		default:
			summary.Violating++
			summary.Violations += scan.violations
		}
	}
	return summary
}

func reportCriterion(summary *ReportSummary, status CriterionStatus, details CriterionDetails, head string) ReportCriterion {
	row := ReportCriterion{CriterionStatus: status, Line: details.Line, Body: details.Body,
		Evidence: []ReportEvidence{}, ManualHistory: []ReportManualReview{}}
	if status.Manual {
		summary.ManualCriteria++
	} else {
		summary.AutomatedCriteria++
		if len(status.Checks) > 0 {
			summary.MappedCriteria++
		}
	}
	current := make(map[int64]bool)
	for _, check := range status.Checks {
		for _, evidence := range check.Evidence {
			current[evidence.ID] = true
			summary.CurrentTestOutcomes[evidence.Result]++
		}
	}
	for _, evidence := range details.Evidence {
		row.Evidence = append(row.Evidence, ReportEvidence{
			EvidenceClassification: classifyEvidence(evidence.evidenceType, evidence.origin, current[evidence.ID], evidence.Revision, head, summary),
			ID:                     evidence.ID, Anchor: evidenceAnchor("automated", evidence.ID), Result: evidence.Result, FailureKind: evidence.FailureKind, Revision: evidence.Revision, Selector: evidence.Selector,
			Profile: evidence.profile, RecordedAt: evidence.Recorded, DurationMS: evidence.durationMS,
			ExitCode: evidence.exitCode, Current: current[evidence.ID], ImportedFrom: evidence.ImportedFrom, Scan: evidence.Scan, Mutation: evidence.Mutation,
		})
		summary.AutomatedEvidence++
		summary.LastEvidence = max(summary.LastEvidence, evidence.Recorded)
	}
	for _, review := range details.ManualEvidence {
		active := status.ManualReview != nil && status.ManualReview.ID == review.ID
		row.ManualHistory = append(row.ManualHistory, ReportManualReview{ManualEvidence: review, Anchor: evidenceAnchor("manual", review.ID),
			EvidenceClassification: classifyEvidence("manual", "human", active, review.Revision, head, summary), Current: active})
		summary.ManualEvidence++
		summary.LastEvidence = max(summary.LastEvidence, review.Recorded)
	}
	summary.countSupport(row)
	return row
}
