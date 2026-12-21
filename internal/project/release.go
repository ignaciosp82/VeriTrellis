package project

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Release decisions. Rejection wins over incompleteness, as in quality gates.
const (
	ReleaseApproved   = "APPROVED"
	ReleaseRejected   = "REJECTED"
	ReleaseIncomplete = "INCOMPLETE"
)

// ReleaseAssessment is the consolidated verdict on a release candidate. It is
// derived from recorded evidence only: nothing is executed, published or signed.
type ReleaseAssessment struct {
	Project      string               `json:"project"`
	Base         ReleaseRevision      `json:"base"`
	Target       ReleaseRevision      `json:"target"`
	EvaluatedAt  time.Time            `json:"evaluated_at"`
	Decision     string               `json:"decision"`
	Reasons      []string             `json:"reasons"`
	Scope        ReleaseScope         `json:"scope"`
	Requirement  map[string]int       `json:"requirement_states"`
	Criterion    map[string]int       `json:"criterion_states"`
	ScopeChanges []ReleaseScopeChange `json:"scope_changes"`
	Regressions  []ReleaseFinding     `json:"regressions"`
	Failures     []ReleaseFinding     `json:"failures"`
	Missing      []ReleaseFinding     `json:"missing_evidence"`
	Gate         GateDecision         `json:"gate"`
	Evidence     []ReleaseEvidence    `json:"evidence"`
}

// ReleaseRevision keeps the name the caller gave next to the commit it resolved to.
type ReleaseRevision struct {
	Name   string `json:"name"`
	Commit string `json:"commit"`
}

type ReleaseScope struct {
	ChangedFiles         int      `json:"changed_files"`
	UnknownImpact        int      `json:"unknown_impact_files"`
	AffectedRequirements []string `json:"potentially_affected_requirements"`
	Requirements         int      `json:"requirements"`
	Criteria             int      `json:"criteria"`
}

// ReleaseFinding is one criterion or check that blocks or qualifies approval.
type ReleaseFinding struct {
	Requirement string           `json:"requirement"`
	Criterion   string           `json:"criterion"`
	Selector    string           `json:"selector,omitempty"`
	Profile     string           `json:"profile,omitempty"`
	State       string           `json:"state"`
	Reason      string           `json:"reason,omitempty"`
	Base        *ReleaseEvidence `json:"base_evidence,omitempty"`
	Head        *ReleaseEvidence `json:"target_evidence,omitempty"`
}

// ReleaseEvidence links a decision to a recorded result at a commit.
type ReleaseEvidence struct {
	Requirement  string `json:"requirement"`
	Criterion    string `json:"criterion"`
	Kind         string `json:"kind"`
	ID           int64  `json:"id"`
	Result       string `json:"result"`
	Revision     string `json:"revision"`
	Selector     string `json:"selector,omitempty"`
	Profile      string `json:"profile,omitempty"`
	Author       string `json:"author,omitempty"`
	ImportedFrom string `json:"imported_from,omitempty"`
	Anchor       string `json:"anchor"`
	Link         string `json:"link,omitempty"`
}

// ReleasePolicy completes a gate policy for release approval: an unset
// minimum verified percentage means 100 and unset maximum regressions mean 0.
func ReleasePolicy(policy *GatePolicy) GatePolicy {
	var p GatePolicy
	if policy != nil {
		p = *policy
	}
	if p.Rules.Minimum == nil {
		all := 100
		p.Rules.Minimum = &all
	}
	if p.Rules.Maximum == nil {
		none := 0
		p.Rules.Maximum = &none
	}
	return p
}

// VerifyRelease assesses the checked-out target against base. The target must
// be the clean worktree commit, because current evidence is evaluated against it.
func VerifyRelease(ctx context.Context, root, base, target string, policy *GatePolicy, reportURL string, now time.Time) (ReleaseAssessment, error) {
	if strings.TrimSpace(base) == "" {
		return ReleaseAssessment{}, errors.New("a base revision is required")
	}
	if target == "" {
		target = "HEAD"
	}
	root, cfg, err := verificationConfiguration(root)
	if err != nil {
		return ReleaseAssessment{}, err
	}
	head, err := cleanRevision(ctx, root, cfg.Storage.Database)
	if err != nil {
		return ReleaseAssessment{}, fmt.Errorf("cannot verify a release: %w", err)
	}
	resolved, err := resolveCommit(ctx, root, target)
	if err != nil {
		return ReleaseAssessment{}, err
	}
	if resolved != head {
		return ReleaseAssessment{}, fmt.Errorf("target %s resolves to %s but the worktree is at %s; check out the target before verifying it", target, resolved, head)
	}
	sources, err := scanRequirements(root, cfg.Paths.Specifications, cfg.Paths.Importer)
	if err != nil {
		return ReleaseAssessment{}, err
	}
	stale := errors.New("requirements out of sync: review vt requirements import, resolve conflicts and run vt requirements import --apply")
	baseCommit, err := resolveCommit(ctx, root, base)
	if err != nil {
		return ReleaseAssessment{}, err
	}
	var membership map[trendKey]bool
	// The assessment only uses evidence recorded at the base and the target: current
	// evidence, the comparison and verified scope changes all match one of the two
	// revisions. Reading the rest of the history would not change it.
	items, err := readCheckedRequirements(ctx, root, cfg.Storage.Database, false, []string{baseCommit, head}, func(conn *sql.Conn, version int) error {
		plan, err := buildPlan(ctx, conn, sources, version)
		if err != nil {
			return err
		}
		for _, entry := range plan {
			if entry.Action != "unchanged" {
				return stale
			}
		}
		snapshots, err := readSnapshots(ctx, conn, version, []string{baseCommit})
		membership = snapshots[baseCommit]
		return err
	})
	if errors.Is(err, stale) {
		// Mappings may already reference new criteria. Do not evaluate them against stale rows.
		previous, files, err := changedFiles(ctx, root, base, head)
		if err != nil {
			return ReleaseAssessment{}, err
		}
		if previous == head {
			return ReleaseAssessment{}, errors.New("base and target resolve to the same commit")
		}
		a := ReleaseAssessment{
			Project: cfg.Project.Name, Base: ReleaseRevision{base, previous}, Target: ReleaseRevision{target, head},
			EvaluatedAt: now.UTC(), Decision: ReleaseIncomplete, ScopeChanges: []ReleaseScopeChange{}, Reasons: []string{stale.Error()},
			Scope:       ReleaseScope{ChangedFiles: len(files), UnknownImpact: len(files), Requirements: len(sources), AffectedRequirements: []string{}},
			Requirement: map[string]int{}, Criterion: map[string]int{},
			Regressions: []ReleaseFinding{}, Failures: []ReleaseFinding{}, Missing: []ReleaseFinding{}, Evidence: []ReleaseEvidence{},
			Gate: GateDecision{Revision: head, Base: previous, EvaluatedAt: now.UTC(), Result: "INDETERMINATE", Rules: []GateRule{}},
		}
		for _, r := range sources {
			a.Scope.Criteria += len(r.Criteria)
		}
		return a, nil
	}
	if err != nil {
		return ReleaseAssessment{}, err
	}
	report, err := reportFromRequirements(ctx, root, baseCommit, cfg, items)
	if err != nil {
		return ReleaseAssessment{}, err
	}
	if report.Revision == "" {
		return ReleaseAssessment{}, fmt.Errorf("cannot verify a release: %s", report.ContextIssue)
	}
	if report.Comparison == nil {
		return ReleaseAssessment{}, fmt.Errorf("cannot compare with %s: %s", base, report.ComparisonIssue)
	}
	if head != report.Revision {
		return ReleaseAssessment{}, errors.New("Git worktree changed during release verification; retry")
	}
	if report.Comparison.Base == report.Revision {
		return ReleaseAssessment{}, errors.New("base and target resolve to the same commit")
	}
	changes, err := separateVerifiedScope(ctx, root, cfg, items, membership, &report)
	if err != nil {
		return ReleaseAssessment{}, err
	}
	assessment := assessRelease(report, ReleaseRevision{base, report.Comparison.Base}, ReleaseRevision{target, report.Revision},
		ReleasePolicy(policy), reportURL, now)
	assessment.ScopeChanges = changes
	return assessment, nil
}

func assessRelease(report VerificationReport, base, target ReleaseRevision, policy GatePolicy, reportURL string, now time.Time) ReleaseAssessment {
	a := ReleaseAssessment{Project: report.Project, Base: base, Target: target, EvaluatedAt: now.UTC(),
		Requirement: report.Summary.RequirementStates, Criterion: report.Summary.CriterionStates,
		Reasons: []string{}, Regressions: []ReleaseFinding{}, Failures: []ReleaseFinding{}, Missing: []ReleaseFinding{}, Evidence: []ReleaseEvidence{}}
	link := func(anchor string) string {
		if reportURL == "" {
			return ""
		}
		page, _, _ := strings.Cut(reportURL, "#")
		return page + "#" + anchor
	}
	diff := report.Comparison
	a.Scope = ReleaseScope{ChangedFiles: len(diff.Files), UnknownImpact: len(diff.Unknown),
		AffectedRequirements: append([]string{}, diff.Affected...), Requirements: len(report.Requirements)}
	type key struct{ requirement, criterion, selector string }
	compared := make(map[key][]ComparedCheck)
	for _, check := range diff.Checks {
		k := key{check.Requirement, check.Criterion, check.Selector}
		compared[k] = append(compared[k], check)
	}
	automated := make(map[int64]ReleaseEvidence)
	for _, requirement := range report.Requirements {
		for _, criterion := range requirement.Criteria {
			a.Scope.Criteria++
			for _, record := range criterion.Evidence {
				ref := ReleaseEvidence{Requirement: requirement.ID, Criterion: criterion.ID, Kind: "automated", ID: record.ID,
					Result: record.Result, Revision: record.Revision, Selector: record.Selector, Profile: record.Profile,
					ImportedFrom: record.ImportedFrom, Anchor: record.Anchor, Link: link(record.Anchor)}
				automated[record.ID] = ref
				if record.Current {
					a.Evidence = append(a.Evidence, ref)
				}
			}
			for _, review := range criterion.ManualHistory {
				if review.Current {
					a.Evidence = append(a.Evidence, ReleaseEvidence{Requirement: requirement.ID, Criterion: criterion.ID, Kind: "manual",
						ID: review.ID, Result: review.Result, Revision: review.Revision, Author: review.Author, ImportedFrom: review.ImportedFrom, Anchor: review.Anchor, Link: link(review.Anchor)})
				}
			}
			finding := ReleaseFinding{Requirement: requirement.ID, Criterion: criterion.ID}
			switch {
			case criterion.State == stateFailed && criterion.Manual:
				finding.State, finding.Reason = stateFailed, "manual review failed at the target"
				a.Failures = append(a.Failures, finding)
			case criterion.State == stateFailed:
				for _, check := range criterion.Checks {
					if check.State != stateFailed {
						continue
					}
					f := finding
					f.Selector, f.State = check.Selector, stateFailed
					for _, e := range check.Evidence {
						if e.Result == "FAILED" {
							f.Profile = e.Profile
							if ref, ok := automated[e.ID]; ok {
								f.Head = &ref
							}
							break
						}
					}
					a.Failures = append(a.Failures, f)
				}
			}
			switch {
			case criterion.State == statePending && criterion.Manual:
				finding.State, finding.Reason = "MISSING_EVIDENCE", "no manual review recorded at the target"
				a.Missing = append(a.Missing, finding)
			case criterion.State == statePending && len(criterion.Checks) == 0:
				finding.State, finding.Reason = "MISSING_EVIDENCE", "no mapped test"
				a.Missing = append(a.Missing, finding)
			case !criterion.Manual:
				for _, check := range criterion.Checks {
					if check.State != statePending {
						continue
					}
					f := finding
					f.Selector, f.State, f.Reason = check.Selector, "MISSING_EVIDENCE", "no current evidence at the target"
					for _, c := range compared[key{requirement.ID, criterion.ID, check.Selector}] {
						if c.State == "PASSED" || c.State == "FIXED" {
							continue
						}
						f.Profile, f.Reason = c.Profile, c.State
						if c.Reason != "" {
							f.Reason += ": " + c.Reason
						}
						break
					}
					a.Missing = append(a.Missing, f)
				}
			}
		}
	}
	for _, check := range diff.Checks {
		if check.State != "REGRESSION" {
			continue
		}
		f := ReleaseFinding{Requirement: check.Requirement, Criterion: check.Criterion, Selector: check.Selector, Profile: check.Profile, State: check.State}
		if ref, ok := automated[check.BaseEvidence]; ok {
			f.Base = &ref
		}
		if ref, ok := automated[check.HeadEvidence]; ok {
			f.Head = &ref
		}
		a.Regressions = append(a.Regressions, f)
	}
	a.Gate = policy.Evaluate(report, true, now)
	a.Decision = ReleaseApproved
	unreachable := false
	total, failed := len(report.Requirements), report.Summary.RequirementStates[stateFailed]
	for _, rule := range a.Gate.Rules {
		switch {
		case rule.Name == minimumVerified && rule.Result == "INDETERMINATE" && total > 0 && report.ContextIssue == "" &&
			100*(total-failed) < rule.Threshold*total && (rule.Exception == nil || !now.Before(rule.Exception.Expires)):
			// Missing evidence cannot raise the verified share above the threshold.
			unreachable = true
			a.Reasons = append(a.Reasons, fmt.Sprintf("%s cannot be met: %s, threshold %d", rule.Name, plural(failed, "failing requirement"), rule.Threshold))
		case rule.Result == "FAILED" && !rule.Waived:
			a.Reasons = append(a.Reasons, fmt.Sprintf("%s failed: observed %s, threshold %d", rule.Name, formatObserved(rule.Observed), rule.Threshold))
		case rule.Result == "INDETERMINATE":
			a.Reasons = append(a.Reasons, fmt.Sprintf("%s is indeterminate: %s", rule.Name, rule.Reason))
		}
	}
	if len(a.Missing) > 0 {
		a.Reasons = append(a.Reasons, plural(len(a.Missing), "required check")+" without current evidence at the target")
	}
	switch {
	case a.Gate.Result == "FAILED" || unreachable:
		a.Decision = ReleaseRejected
	case len(a.Missing) > 0 || a.Gate.Result != "PASSED":
		a.Decision = ReleaseIncomplete
	}
	return a
}

func formatObserved(value *float64) string {
	if value == nil {
		return "unknown"
	}
	return strconv.FormatFloat(*value, 'f', -1, 64)
}
