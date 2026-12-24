package project

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"time"
)

const (
	trendNoEvidence = "NO_EVIDENCE"

	// Scope sources for one revision of a trend.
	ScopeSnapshot  = "snapshot"
	ScopeInherited = "inherited"
	ScopeCurrent   = "current"

	DefaultTrendLimit = 10
	MaxTrendLimit     = 1000
)

// VerificationTrend orders recorded outcomes along the first-parent ancestry of HEAD.
type VerificationTrend struct {
	Head      string          `json:"head"`
	Path      string          `json:"path"`
	Limit     int             `json:"limit"`
	Revisions []TrendRevision `json:"revisions"`
}

// TrendRevision summarizes the requirements in scope at one revision.
type TrendRevision struct {
	Revision     string             `json:"revision"`
	CommittedAt  string             `json:"committed_at"`
	Subject      string             `json:"subject"`
	Scope        string             `json:"scope"`
	Total        int                `json:"total"`
	Counts       map[string]int     `json:"counts"`
	Gap          bool               `json:"gap"`
	Added        []ScopeChange      `json:"added"`
	Removed      []ScopeChange      `json:"removed"`
	Regressions  []string           `json:"regressions"`
	Recoveries   []string           `json:"recoveries"`
	Requirements []TrendRequirement `json:"requirements"`
}

// ScopeChange names a requirement, or one of its criteria, that entered or left the scope.
type ScopeChange struct {
	Requirement string `json:"requirement"`
	Criterion   string `json:"criterion,omitempty"`
}

// TrendRequirement records the observed state of one requirement and the attempts behind it.
type TrendRequirement struct {
	ID         string  `json:"id"`
	State      string  `json:"state"`
	Automated  []int64 `json:"automated_evidence"`
	Manual     []int64 `json:"manual_evidence"`
	Transition string  `json:"transition,omitempty"`
}

type trendKey [2]int64

type trendRow struct {
	criterion int64
	id        int64
	revision  string
	selector  string
	profile   string
	result    string
	recorded  string
	manual    bool
}

type trendCommit struct{ hash, committed, subject string }

// ReadVerificationTrend reads Git ancestry and persisted evidence without running checks.
func ReadVerificationTrend(ctx context.Context, root string, limit int) (VerificationTrend, error) {
	if limit < 1 || limit > MaxTrendLimit {
		return VerificationTrend{}, fmt.Errorf("--limit must be between 1 and %d", MaxTrendLimit)
	}
	root, cfg, err := verificationConfiguration(root)
	if err != nil {
		return VerificationTrend{}, err
	}
	commits, err := firstParentPath(ctx, root, limit)
	if err != nil {
		return VerificationTrend{}, err
	}
	trend := VerificationTrend{Head: commits[0].hash, Path: "first-parent", Limit: limit, Revisions: []TrendRevision{}}
	slices.Reverse(commits)
	revisions := make([]string, len(commits))
	for i, commit := range commits {
		revisions[i] = commit.hash
	}
	db, err := openReadOnlyDatabase(root, cfg.Storage.Database)
	if err != nil {
		return VerificationTrend{}, err
	}
	defer db.Close()
	var (
		names     map[trendKey]string
		current   map[trendKey]bool
		snapshots map[string]map[trendKey]bool
		rows      map[string][]trendRow
	)
	err = databaseTransaction(ctx, db, false, func(conn *sql.Conn) error {
		version, err := databaseVersion(ctx, conn, false)
		if err != nil {
			return err
		}
		if version < 4 {
			return errors.New("the project database has no recorded evidence; run vt requirements import and vt verify first")
		}
		if names, current, err = readTrendScope(ctx, conn, version); err != nil {
			return err
		}
		if snapshots, err = readSnapshots(ctx, conn, version, revisions); err != nil {
			return err
		}
		rows, err = readTrendEvidence(ctx, conn, revisions)
		return err
	})
	if err != nil {
		return VerificationTrend{}, err
	}
	var previousScope map[trendKey]bool
	previousStates := map[string]string{}
	for i, commit := range commits {
		scope, source := snapshots[commit.hash], ScopeSnapshot
		if scope == nil && previousScope != nil {
			scope, source = previousScope, ScopeInherited
		}
		if scope == nil {
			// Revisions before any recorded import fall back to the imported set.
			scope, source = current, ScopeCurrent
		}
		entry := evaluateTrendRevision(commit, source, scope, names, rows[commit.hash])
		if i > 0 {
			entry.Added = scopeDifference(scope, previousScope, names)
			entry.Removed = scopeDifference(previousScope, scope, names)
		}
		for j := range entry.Requirements {
			requirement := &entry.Requirements[j]
			before, seen := previousStates[requirement.ID]
			switch {
			case i == 0 || !seen:
			case before == trendNoEvidence || requirement.State == trendNoEvidence:
				// No outcome is inferred across missing evidence.
			case before == stateVerified && requirement.State == stateFailed:
				requirement.Transition = "REGRESSION"
				entry.Regressions = append(entry.Regressions, requirement.ID)
			case before == stateFailed && requirement.State == stateVerified:
				requirement.Transition = "RECOVERY"
				entry.Recoveries = append(entry.Recoveries, requirement.ID)
			}
		}
		previousStates = map[string]string{}
		for _, requirement := range entry.Requirements {
			previousStates[requirement.ID] = requirement.State
		}
		previousScope = scope
		trend.Revisions = append(trend.Revisions, entry)
	}
	return trend, nil
}

func firstParentPath(ctx context.Context, root string, limit int) ([]trendCommit, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", "-c", "core.fsmonitor=false", "log", "--first-parent",
		fmt.Sprintf("--max-count=%d", limit), "--format=%H%x00%cI%x00%s%x00", "HEAD", "--")
	cmd.Dir = root
	cmd.Env = gitReadEnvironment(ctx, root)
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("a Git repository with at least one commit is required: %w", err)
	}
	fields := strings.Split(string(output), "\x00")
	var commits []trendCommit
	for i := 0; i+2 < len(fields); i += 3 {
		commits = append(commits, trendCommit{strings.TrimSpace(fields[i]), fields[i+1], fields[i+2]})
	}
	if len(commits) == 0 {
		return nil, errors.New("a Git repository with at least one commit is required")
	}
	return commits, nil
}

// readTrendScope names every requirement and criterion, retired or not, and returns the active set.
func readTrendScope(ctx context.Context, conn *sql.Conn, version int) (map[trendKey]string, map[trendKey]bool, error) {
	retired := "0"
	if version >= 6 {
		retired = "retired"
	}
	names := map[trendKey]string{}
	active := map[trendKey]bool{}
	rows, err := conn.QueryContext(ctx, `SELECT id,0,coalesce(external_id,'local:'||id),`+retired+` FROM requirement UNION ALL
 SELECT c.requirement_id,c.id,coalesce(c.external_id,'local:'||c.id),CASE WHEN `+qualified(retired, "c")+`=1 OR `+qualified(retired, "r")+`=1 THEN 1 ELSE 0 END
 FROM criterion c JOIN requirement r ON r.id=c.requirement_id`)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var key trendKey
		var name string
		var isRetired int
		if err := rows.Scan(&key[0], &key[1], &name, &isRetired); err != nil {
			return nil, nil, err
		}
		names[key] = name
		if isRetired == 0 {
			active[key] = true
		}
	}
	return names, active, rows.Err()
}

func qualified(column, table string) string {
	if column == "0" {
		return column
	}
	return table + "." + column
}

func readSnapshots(ctx context.Context, conn *sql.Conn, version int, revisions []string) (map[string]map[trendKey]bool, error) {
	snapshots := map[string]map[trendKey]bool{}
	if version < 6 {
		return snapshots, nil
	}
	rows, err := conn.QueryContext(ctx, `SELECT revision,requirement_id,criterion_id FROM import_membership
 WHERE revision IN (`+placeholders(len(revisions))+`)`, anySlice(revisions)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var revision string
		var key trendKey
		if err := rows.Scan(&revision, &key[0], &key[1]); err != nil {
			return nil, err
		}
		if snapshots[revision] == nil {
			snapshots[revision] = map[trendKey]bool{}
		}
		if key != (trendKey{}) {
			snapshots[revision][key] = true
		}
	}
	return snapshots, rows.Err()
}

func readTrendEvidence(ctx context.Context, conn *sql.Conn, revisions []string) (map[string][]trendRow, error) {
	args := append(anySlice(revisions), anySlice(revisions)...)
	rows, err := conn.QueryContext(ctx, `SELECT criterion_id,id,revision,selector,profile,result,recorded_at,0 FROM verification_evidence
 WHERE revision IN (`+placeholders(len(revisions))+`) UNION ALL
 SELECT criterion_id,id,revision,'','',result,recorded_at,1 FROM manual_evidence
 WHERE revision IN (`+placeholders(len(revisions))+`)`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	evidence := map[string][]trendRow{}
	for rows.Next() {
		var row trendRow
		if err := rows.Scan(&row.criterion, &row.id, &row.revision, &row.selector, &row.profile, &row.result, &row.recorded, &row.manual); err != nil {
			return nil, err
		}
		evidence[row.revision] = append(evidence[row.revision], row)
	}
	for _, list := range evidence {
		// The latest attempt of each check decides, so retries do not inflate counts.
		slices.SortFunc(list, func(a, b trendRow) int {
			return cmp.Or(cmp.Compare(b.recorded, a.recorded), cmp.Compare(b.id, a.id))
		})
	}
	return evidence, rows.Err()
}

func evaluateTrendRevision(commit trendCommit, source string, scope map[trendKey]bool, names map[trendKey]string, evidence []trendRow) TrendRevision {
	entry := TrendRevision{Revision: commit.hash, CommittedAt: commit.committed, Subject: commit.subject, Scope: source,
		Counts: map[string]int{stateVerified: 0, statePartiallyVerified: 0, stateFailed: 0, trendNoEvidence: 0},
		Added:  []ScopeChange{}, Removed: []ScopeChange{}, Regressions: []string{}, Recoveries: []string{},
		Requirements: []TrendRequirement{}}
	criteria := map[int64][]int64{}
	for key := range scope {
		if key[1] == 0 {
			if _, ok := criteria[key[0]]; !ok {
				criteria[key[0]] = nil
			}
		} else if scope[trendKey{key[0], 0}] {
			criteria[key[0]] = append(criteria[key[0]], key[1])
		}
	}
	byCriterion := map[int64][]trendRow{}
	for _, row := range evidence {
		byCriterion[row.criterion] = append(byCriterion[row.criterion], row)
	}
	for requirementID, ids := range criteria {
		requirement := TrendRequirement{ID: names[trendKey{requirementID, 0}], State: trendNoEvidence,
			Automated: []int64{}, Manual: []int64{}}
		verified, observed, failed := 0, 0, false
		for _, criterionID := range ids {
			state := trendNoEvidence
			seen := map[[2]string]bool{}
			for _, row := range byCriterion[criterionID] {
				check := [2]string{row.selector, row.profile}
				if row.manual {
					check = [2]string{"\x00manual"}
				}
				if seen[check] {
					continue
				}
				seen[check] = true
				if row.manual {
					requirement.Manual = append(requirement.Manual, row.id)
				} else {
					requirement.Automated = append(requirement.Automated, row.id)
				}
				// As in vt status, only FAILED fails and only PASSED verifies. A latest attempt that
				// was skipped, timed out or errored is observed but leaves the criterion unverified.
				switch {
				case row.result == "FAILED":
					state = stateFailed
				case row.result != "PASSED" && state != stateFailed:
					state = statePending
				case state == trendNoEvidence:
					state = stateVerified
				}
			}
			switch state {
			case stateVerified:
				verified++
				observed++
			case stateFailed:
				failed = true
				observed++
			case statePending:
				observed++
			}
		}
		switch {
		case failed:
			requirement.State = stateFailed
		case verified > 0 && verified == len(ids):
			requirement.State = stateVerified
		case observed > 0:
			requirement.State = statePartiallyVerified
		}
		slices.Sort(requirement.Automated)
		slices.Sort(requirement.Manual)
		entry.Counts[requirement.State]++
		entry.Requirements = append(entry.Requirements, requirement)
	}
	slices.SortFunc(entry.Requirements, func(a, b TrendRequirement) int { return cmp.Compare(a.ID, b.ID) })
	entry.Total = len(entry.Requirements)
	entry.Gap = entry.Total > 0 && entry.Counts[trendNoEvidence] == entry.Total
	return entry
}

func scopeDifference(from, without map[trendKey]bool, names map[trendKey]string) []ScopeChange {
	changes := []ScopeChange{}
	for key := range from {
		if without[key] || key[1] != 0 && (!from[trendKey{key[0], 0}] || !without[trendKey{key[0], 0}]) {
			// Criteria follow their requirement when the requirement itself changes.
			continue
		}
		change := ScopeChange{Requirement: names[trendKey{key[0], 0}]}
		if key[1] != 0 {
			change.Criterion = names[key]
		}
		changes = append(changes, change)
	}
	slices.SortFunc(changes, func(a, b ScopeChange) int {
		return cmp.Or(cmp.Compare(a.Requirement, b.Requirement), cmp.Compare(a.Criterion, b.Criterion))
	})
	return changes
}

func placeholders(n int) string {
	return strings.TrimSuffix(strings.Repeat("?,", n), ",")
}

func anySlice(values []string) []any {
	result := make([]any, len(values))
	for i, value := range values {
		result[i] = value
	}
	return result
}
