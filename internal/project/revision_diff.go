package project

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

type FileChange struct {
	Path   string `json:"path"`
	Change string `json:"change"`
}

type ComparedCheck struct {
	Requirement  string   `json:"requirement"`
	Criterion    string   `json:"criterion"`
	Selector     string   `json:"selector"`
	Profile      string   `json:"profile,omitempty"`
	State        string   `json:"state"`
	Affected     bool     `json:"potentially_affected"`
	Impact       string   `json:"impact,omitempty"`
	ImpactPath   []string `json:"impact_path,omitempty"`
	BaseEvidence int64    `json:"base_evidence,omitempty"`
	HeadEvidence int64    `json:"head_evidence,omitempty"`
	Reason       string   `json:"reason,omitempty"`
}

type RevisionDiff struct {
	Removed  []Removal          `json:"removed,omitempty"`
	Base     string             `json:"base"`
	Head     string             `json:"head"`
	Files    []FileChange       `json:"files"`
	Unknown  []string           `json:"unknown_impact"`
	Affected []string           `json:"potentially_affected"`
	Checks   []ComparedCheck    `json:"checks"`
	Plans    []VerificationPlan `json:"-"`
	// Dependency graph results, present only when impact.graph is configured.
	ImpactGraph    string   `json:"impact_graph,omitempty"`
	ImpactIssue    string   `json:"impact_issue,omitempty"`
	GraphRevisions []string `json:"impact_graph_revisions,omitempty"`
	// ImpactWarnings names base-revision graphs that were ignored because they are invalid.
	ImpactWarnings []string          `json:"impact_warnings,omitempty"`
	UnknownReasons map[string]string `json:"unknown_reasons,omitempty"`
	Inferred       []InferredImpact  `json:"inferred,omitempty"`
	Runnable       int               `json:"runnable_checks"`
	planInferred   []bool
}

// ExplicitOnly drops the plans selected only through the dependency graph.
// Inferred candidates remain listed so the reviewer still sees them.
func (diff RevisionDiff) ExplicitOnly() RevisionDiff {
	plans := make([]VerificationPlan, 0, len(diff.Plans))
	for i, plan := range diff.Plans {
		if !diff.planInferred[i] {
			plans = append(plans, plan)
		}
	}
	diff.Plans, diff.planInferred = plans, make([]bool, len(plans))
	return diff
}

// SelectedCounts returns how many selected plans come from explicit links and from the graph.
func (diff RevisionDiff) SelectedCounts() (explicit, inferred int) {
	for i := range diff.Plans {
		if diff.planInferred[i] {
			inferred++
		} else {
			explicit++
		}
	}
	return explicit, inferred
}

// PlanImpact returns the dependency path that selected a plan, or nil for an explicit link.
func (diff RevisionDiff) PlanImpact(i int) []string {
	if !diff.planInferred[i] {
		return nil
	}
	plan := diff.Plans[i]
	for _, check := range diff.Checks {
		if check.Requirement == plan.Requirement && check.Criterion == plan.Criterion && check.Profile == plan.Profile {
			return check.ImpactPath
		}
	}
	return nil
}

func (diff RevisionDiff) Approval() string {
	var digests []string
	for _, plan := range diff.Plans {
		digests = append(digests, plan.batchDigest())
	}
	return fingerprint(struct {
		Base, Head string
		Digests    []string
	}{diff.Base, diff.Head, digests})
}

// CompareRevisions reads Git and persisted evidence without running checks.
func CompareRevisions(ctx context.Context, root, base string) (RevisionDiff, error) {
	root, cfg, err := verificationConfiguration(root)
	if err != nil {
		return RevisionDiff{}, err
	}
	items, err := readProjectRequirements(ctx, root, cfg.Storage.Database)
	if err != nil {
		return RevisionDiff{}, err
	}
	return compareRevisions(ctx, root, base, cfg, items, false)
}

// CompareExplicitRevisions compares revisions for explicit-link selection only. It reads
// the dependency graph to list inferred candidates when the graph is valid, but a graph
// problem is recorded in ImpactIssue instead of failing, and inferred plans are dropped.
func CompareExplicitRevisions(ctx context.Context, root, base string) (RevisionDiff, error) {
	root, cfg, err := verificationConfiguration(root)
	if err != nil {
		return RevisionDiff{}, err
	}
	items, err := readProjectRequirements(ctx, root, cfg.Storage.Database)
	if err != nil {
		return RevisionDiff{}, err
	}
	report, err := compareRevisions(ctx, root, base, cfg, items, true)
	if err != nil {
		return RevisionDiff{}, err
	}
	return report.ExplicitOnly(), nil
}

// compareRevisions fails on an invalid dependency graph unless lenientGraph is set, in which case
// the graph problem is recorded in ImpactIssue and impact falls back to explicit links.
func compareRevisions(ctx context.Context, root, base string, cfg configuration, items []RequirementDetails, lenientGraph bool) (RevisionDiff, error) {
	if base == "" {
		base = cfg.Git.BaseRevision
		if base == "" {
			base = "HEAD^"
		}
	}
	head, err := cleanRevision(ctx, root, cfg.Storage.Database)
	if err != nil {
		return RevisionDiff{}, err
	}
	base, files, err := changedFiles(ctx, root, base, head)
	if err != nil {
		return RevisionDiff{}, err
	}
	docs, err := loadMappings(root, cfg.Paths.Mappings)
	if err != nil {
		return RevisionDiff{}, err
	}
	sources, err := scanRequirements(root, cfg.Paths.Specifications, cfg.Paths.Importer)
	if err != nil {
		return RevisionDiff{}, err
	}
	report := RevisionDiff{Base: base, Head: head, Files: files, Unknown: []string{},
		Affected: []string{}, Checks: []ComparedCheck{}}
	report.Removed, err = readRemovals(ctx, root, cfg.Storage.Database, base, items)
	if err != nil {
		return RevisionDiff{}, err
	}
	impacts := make(map[string]bool, len(files))
	deleted := make(map[string]bool)
	changed := make([]string, 0, len(files))
	for _, change := range files {
		impacts[change.Path] = false
		deleted[change.Path] = change.Change == "D"
		changed = append(changed, change.Path)
	}
	var reach *impactReach
	if cfg.Impact.Graph != "" {
		graph, used, warnings, err := readImpactGraph(ctx, root, cfg.Impact.Graph, head, base)
		switch {
		case err != nil && !lenientGraph:
			return RevisionDiff{}, err
		case err != nil:
			report.ImpactIssue = err.Error()
		default:
			report.ImpactGraph, report.GraphRevisions, report.ImpactWarnings = cfg.Impact.Graph, used, warnings
			report.UnknownReasons, report.Inferred = map[string]string{}, []InferredImpact{}
			reach = newImpactReach(graph, changed)
		}
	}
	bySelector := cfg.profilesBySelector()
	type profileResult struct {
		profile resolvedProfile
		err     error
	}
	profiles := make(map[string]profileResult)
	env := verificationEnvironment()
	for _, item := range items {
		item.Criteria = slices.Clone(item.Criteria)
		if err := attachTestLinks(docs, &item); err != nil {
			return RevisionDiff{}, err
		}
		reqImpact := markRequirementImpact(impacts, item)
		reqInferred := reach.best(requirementAnchors(item)...)
		itemImpact := reqImpact
		for _, criterion := range item.Criteria {
			criterionImpact := markCriterionImpact(impacts, criterion) || reqImpact
			criterionInferred := shorterPath(reqInferred, reach.best(criterionAnchors(criterion)...))
			linked := make(map[string]bool)
			linkedInferred := make(map[string][]string)
			for _, link := range criterion.Tests {
				linked[link.Selector] = markTestImpact(impacts, link) || linked[link.Selector]
				linkedInferred[link.Selector] = shorterPath(linkedInferred[link.Selector], reach.best(testAnchors(link)...))
				itemImpact = itemImpact || linked[link.Selector]
			}
			itemImpact = itemImpact || criterionImpact
			explicitCriterion := criterionImpact
			for _, value := range linked {
				explicitCriterion = explicitCriterion || value
			}
			var inferredPath []string
			for _, selector := range slices.Sorted(maps.Keys(linked)) {
				if !criterionImpact && !linked[selector] {
					inferredPath = shorterPath(inferredPath, linkedInferred[selector])
				}
			}
			if !explicitCriterion {
				inferredPath = shorterPath(inferredPath, criterionInferred)
			}
			if reach != nil && inferredPath != nil && !explicitCriterion {
				report.Inferred = append(report.Inferred, InferredImpact{Requirement: item.ID, Criterion: criterion.ID,
					Origin: inferredPath[0], Path: inferredPath})
			}
			for _, selector := range slices.Sorted(maps.Keys(linked)) {
				affected := criterionImpact || linked[selector]
				var impactPath []string
				if !affected {
					impactPath = shorterPath(criterionInferred, linkedInferred[selector])
				}
				check := ComparedCheck{Requirement: item.ID, Criterion: criterion.ID, Selector: selector, Affected: affected}
				switch {
				case reach == nil:
				case affected:
					check.Impact = "explicit"
				case impactPath != nil:
					check.Impact, check.ImpactPath = "inferred", impactPath
				}
				if reason := cfg.selectionIssues[selector]; reason != "" {
					check.State, check.Reason = "BLOCKED", reason
					report.Checks = append(report.Checks, check)
					continue
				}
				for _, name := range bySelector[selector] {
					check.Profile, check.Reason, check.State = name, "", ""
					check.BaseEvidence, check.HeadEvidence = 0, 0
					resolved, ok := profiles[name]
					if !ok {
						resolved.profile, resolved.err = resolveProfile(ctx, cfg, name)
						profiles[name] = resolved
					}
					switch {
					case deleted[selectorFile(selector)]:
						check.State = "REMOVED_TEST"
					case resolved.err != nil:
						check.State, check.Reason = "BLOCKED", resolved.err.Error()
					case !matchesSource(sources, item, criterion):
						check.State, check.Reason = "BLOCKED", "reimport the changed criterion before verification"
					default:
						plan, err := buildVerificationPlan(root, head, cfg.Storage.Database, item, criterion, name, resolved.profile, env)
						if err != nil {
							return RevisionDiff{}, err
						}
						basePlan, err := buildVerificationPlan(root, base, cfg.Storage.Database, item, criterion, name, resolved.profile, env)
						if err != nil {
							return RevisionDiff{}, err
						}
						classifyCheck(&check, criterion.Evidence, basePlan, plan, cfg.Profiles[name], cfg.matchMode())
						report.Runnable++
						if affected || impactPath != nil {
							report.Plans = append(report.Plans, plan)
							report.planInferred = append(report.planInferred, !affected)
						}
					}
					report.Checks = append(report.Checks, check)
				}
				if len(bySelector[selector]) == 0 {
					check.State = "NO_PROFILE"
					if len(cfg.automatic) > 0 {
						check.Reason = cfg.unsupported(selector)
					}
					report.Checks = append(report.Checks, check)
				}
			}
			seenRemoved := make(map[[2]string]bool)
			for _, evidence := range criterion.Evidence {
				key := [2]string{evidence.Selector, evidence.profile}
				_, linkExists := linked[evidence.Selector]
				if evidence.Revision != base || seenRemoved[key] || linkExists && cfg.Profiles[evidence.profile].Selector == evidence.Selector {
					continue
				}
				seenRemoved[key] = true
				report.Checks = append(report.Checks, ComparedCheck{Requirement: item.ID, Criterion: criterion.ID,
					Selector: evidence.Selector, Profile: evidence.profile, State: "UNMAPPED_CHECK",
					BaseEvidence: evidence.ID, Affected: criterionImpact})
			}
		}
		if itemImpact {
			report.Affected = append(report.Affected, item.ID)
		}
	}
	for _, change := range files {
		if impacts[change.Path] {
			continue
		}
		if reach == nil {
			report.Unknown = append(report.Unknown, change.Path)
		} else if reason := reach.unknownReason(change.Path); reason != "" {
			report.Unknown = append(report.Unknown, change.Path)
			report.UnknownReasons[change.Path] = reason
		}
	}
	if current, err := cleanRevision(ctx, root, cfg.Storage.Database); err != nil || current != head {
		return RevisionDiff{}, errors.New("Git worktree changed during comparison; retry")
	}
	return report, nil
}

func classifyCheck(check *ComparedCheck, evidence []HistoricalEvidence, base, head VerificationPlan, declared verificationProfile, mode string) {
	before, baseExists := latestComparable(evidence, base, declared, mode)
	after, headExists := latestComparable(evidence, head, declared, mode)
	check.BaseEvidence, check.HeadEvidence = before.ID, after.ID
	switch after.Result {
	case "":
		check.State = "NOT_RUN"
		if headExists {
			check.State = "INCOMPARABLE"
		}
	case "SKIPPED":
		check.State = "SKIPPED"
	case "FAILED":
		switch before.Result {
		case "PASSED":
			check.State = "REGRESSION"
		case "FAILED":
			check.State = "PREEXISTING_FAILURE"
		default:
			check.State = "NEW_FAILURE"
			if baseExists {
				check.State = "INCOMPARABLE"
			}
		}
	case "PASSED":
		check.State = "PASSED"
		if before.Result == "FAILED" {
			check.State = "FIXED"
		}
	default:
		check.State = "INDETERMINATE"
	}
}

func latestComparable(evidence []HistoricalEvidence, plan VerificationPlan, declared verificationProfile, mode string) (HistoricalEvidence, bool) {
	exists := false
	for _, record := range evidence {
		if record.Revision == plan.Revision && record.Selector == plan.Selector && record.profile == plan.Profile {
			exists = true
			if record.matchesPlan(plan, declared, mode) {
				return record, true
			}
		}
	}
	return HistoricalEvidence{}, exists
}

func markRequirementImpact(impacts map[string]bool, item RequirementDetails) bool {
	affected := markImpact(impacts, append([]string{item.Source}, item.Files...)...)
	affected = markTaskImpact(impacts, item.Tasks) || affected
	for _, link := range item.Tests {
		affected = markTestImpact(impacts, link) || affected
	}
	return affected
}

func markCriterionImpact(impacts map[string]bool, criterion CriterionDetails) bool {
	affected := markImpact(impacts, criterion.Files...)
	affected = markTaskImpact(impacts, criterion.Tasks) || affected
	return markImpact(impacts, criterion.ManualSources...) || affected
}

func markTestImpact(impacts map[string]bool, link TestLink) bool {
	return markImpact(impacts, link.Source, selectorFile(link.Selector))
}

func markTaskImpact(impacts map[string]bool, tasks []TaskLink) bool {
	affected := false
	for _, task := range tasks {
		affected = markImpact(impacts, task.Source, task.DeclaredIn) || affected
		affected = markImpact(impacts, task.Files...) || affected
		affected = markImpact(impacts, task.LinkedFrom...) || affected
	}
	return affected
}

func markImpact(impacts map[string]bool, paths ...string) bool {
	matched := false
	for _, path := range paths {
		if _, ok := impacts[path]; ok {
			impacts[path] = true
			matched = true
		}
	}
	return matched
}

func selectorFile(selector string) string {
	path, _, explicit := strings.Cut(selector, "::")
	if explicit && filepath.IsLocal(path) && strings.HasSuffix(path, ".py") {
		return filepath.ToSlash(filepath.Clean(path))
	}
	return ""
}

func changedFiles(ctx context.Context, root, base, head string) (string, []FileChange, error) {
	env := gitReadEnvironment(ctx, root)
	git := func(args ...string) ([]byte, error) {
		cmd := exec.CommandContext(ctx, "git", args...)
		cmd.Dir, cmd.Env = root, env
		return cmd.Output()
	}
	value, err := git("rev-parse", "--verify", "--end-of-options", base+"^{commit}")
	if err != nil {
		return "", nil, fmt.Errorf("cannot resolve base revision %q: %w%s", base, gitFailure(err), shallowHint(ctx, root))
	}
	base = strings.TrimSpace(string(value))
	if _, err := git("merge-base", "--is-ancestor", base, head); err != nil {
		return "", nil, errors.New("the base commit must be an ancestor of the current revision" + shallowHint(ctx, root))
	}
	data, err := git("diff", "--no-ext-diff", "--no-textconv", "--no-renames", "--name-status", "-z", base, head, "--")
	if err != nil {
		return "", nil, fmt.Errorf("compare Git revisions: %w", gitFailure(err))
	}
	parts := strings.Split(strings.TrimSuffix(string(data), "\x00"), "\x00")
	files := []FileChange{}
	if len(data) != 0 {
		if len(parts)%2 != 0 {
			return "", nil, errors.New("malformed Git name-status output")
		}
		for i := 0; i < len(parts); i += 2 {
			files = append(files, FileChange{Change: parts[i], Path: parts[i+1]})
		}
	}
	return base, files, nil
}
