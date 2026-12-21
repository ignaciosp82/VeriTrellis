package project

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
)

// States of a group of comparable attempts in the test quality analysis.
const (
	QualityFlaky       = "FLAKY"
	QualityUnconfirmed = "UNCONFIRMED"
	QualityNoOutcome   = "NO_OUTCOME"
	QualityConsistent  = "CONSISTENT"

	DefaultMinimumAttempts = 5
	MaxMinimumAttempts     = 1000
)

// TestQuality groups recorded attempts that can be compared and flags checks
// that both passed and failed under the same revision and execution context.
type TestQuality struct {
	MinimumAttempts int            `json:"minimum_attempts"`
	All             bool           `json:"all"`
	Counts          map[string]int `json:"counts"`
	Checks          []QualityCheck `json:"checks"`
}

// QualityCheck is one check observed on one revision in one execution context.
type QualityCheck struct {
	Status      string `json:"status"`
	Requirement string `json:"requirement"`
	Criterion   string `json:"criterion"`
	Profile     string `json:"profile"`
	Selector    string `json:"selector"`
	Revision    string `json:"revision"`
	// Context identifies the execution context; Contexts counts the contexts in
	// which the same check was recorded on the same revision.
	Context  string           `json:"context"`
	Contexts int              `json:"contexts"`
	Attempts int              `json:"attempts"`
	Passed   int              `json:"passed"`
	Failed   int              `json:"failed"`
	Timeouts int              `json:"timeouts"`
	Errors   int              `json:"errors"`
	Skipped  int              `json:"skipped"`
	Evidence []QualityAttempt `json:"evidence"`
}

// QualityAttempt links one recorded attempt behind a quality status.
type QualityAttempt struct {
	ID           int64  `json:"id"`
	Result       string `json:"result"`
	FailureKind  string `json:"failure_kind,omitempty"`
	Recorded     string `json:"recorded_at"`
	ImportedFrom string `json:"imported_from,omitempty"`
}

// Decisive counts the attempts that passed or failed. Timeouts, execution
// errors and skipped attempts say nothing about the behavior under test.
func (check QualityCheck) Decisive() int {
	return check.Passed + check.Failed
}

func (check QualityCheck) listed() bool {
	return check.Status != QualityConsistent || check.Timeouts+check.Errors != 0
}

var qualityOrder = []string{QualityFlaky, QualityUnconfirmed, QualityNoOutcome, QualityConsistent}

func validateMinimumAttempts(value int) error {
	if value < 2 || value > MaxMinimumAttempts {
		return fmt.Errorf("quality.minimum_attempts must be between 2 and %d", MaxMinimumAttempts)
	}
	return nil
}

// ReadTestQuality reads recorded automated evidence of active criteria without
// running checks. Without all, only flagged checks and checks with execution
// errors are listed; the counts always cover every group.
func ReadTestQuality(ctx context.Context, root string, all bool) (TestQuality, error) {
	root, cfg, err := verificationConfiguration(root)
	if err != nil {
		return TestQuality{}, err
	}
	minimum := DefaultMinimumAttempts
	if cfg.Quality.MinimumAttempts != nil {
		minimum = *cfg.Quality.MinimumAttempts
	}
	db, err := openReadOnlyDatabase(root, cfg.Storage.Database)
	if err != nil {
		return TestQuality{}, fmt.Errorf("open project database: %w", err)
	}
	defer db.Close()
	var quality TestQuality
	err = databaseTransaction(ctx, db, false, func(conn *sql.Conn) error {
		version, err := databaseVersion(ctx, conn, false)
		if err != nil {
			return err
		}
		if version < 3 {
			return errors.New("the project database has no recorded evidence; run vt requirements import and vt verify first")
		}
		quality, err = evaluateTestQuality(ctx, conn, version, minimum, all)
		return err
	})
	return quality, err
}

// evaluateTestQuality counts every group and lists flagged groups and groups with
// execution errors, or every group with all. Without all, attempts are read only for
// the listed groups; with all, one ordered pass reads counts and attempts together.
func evaluateTestQuality(ctx context.Context, conn *sql.Conn, version, minimum int, all bool) (TestQuality, error) {
	if all {
		checks, err := readAllQualityGroups(ctx, conn, version)
		if err != nil {
			return TestQuality{}, err
		}
		quality, _ := summarizeQuality(checks, minimum, true)
		return quality, nil
	}
	checks, groups, err := readQualityGroups(ctx, conn, version)
	if err != nil {
		return TestQuality{}, err
	}
	quality, positions := summarizeQuality(checks, minimum, false)
	listed := make([]*QualityCheck, len(positions))
	listedGroups := make([]qualityGroup, len(positions))
	for i, position := range positions {
		listed[i], listedGroups[i] = &quality.Checks[i], groups[position]
	}
	if err := readQualityAttempts(ctx, conn, version, listed, listedGroups); err != nil {
		return TestQuality{}, err
	}
	sortQuality(quality.Checks)
	return quality, nil
}

// summarizeQuality assigns each group its status, counts them and returns the listed
// groups in their reading order with their positions in checks.
func summarizeQuality(checks []QualityCheck, minimum int, all bool) (TestQuality, []int) {
	quality := TestQuality{MinimumAttempts: minimum, All: all, Counts: map[string]int{}, Checks: []QualityCheck{}}
	for _, status := range qualityOrder {
		quality.Counts[status] = 0
	}
	var positions []int
	for i, check := range checks {
		check.Status = qualityStatus(check, minimum)
		quality.Counts[check.Status]++
		if all || check.listed() {
			quality.Checks = append(quality.Checks, check)
			positions = append(positions, i)
		}
	}
	if all {
		sortQuality(quality.Checks)
	}
	return quality, positions
}

func sortQuality(checks []QualityCheck) {
	slices.SortStableFunc(checks, func(a, b QualityCheck) int {
		return cmp.Compare(slices.Index(qualityOrder, a.Status), slices.Index(qualityOrder, b.Status))
	})
}

func qualityStatus(check QualityCheck, minimum int) string {
	switch {
	case check.Passed > 0 && check.Failed > 0 && check.Decisive() >= minimum:
		return QualityFlaky
	case check.Passed > 0 && check.Failed > 0:
		return QualityUnconfirmed
	case check.Decisive() == 0:
		return QualityNoOutcome
	default:
		return QualityConsistent
	}
}

// qualityGroup identifies one group of comparable attempts by criterion row,
// profile, selector, revision and execution context.
type qualityGroup struct {
	criterion                            int64
	profile, selector, revision, context string
}

// qualityColumns returns the context, imported and failure kind expressions for a schema.
// Local evidence matches its plan hash, which covers the command, executable,
// platform and environment. Bundles carry no plan or environment, so imported
// evidence is compared by its strict context: platform, executable and image.
func qualityColumns(version int) (context, imported, failureKind string) {
	context, imported, failureKind = "e.plan_hash", "''", "''"
	if version >= 7 {
		context = "CASE WHEN e.imported_from = '' THEN e.plan_hash WHEN e.context_strict = '' THEN '' ELSE 'strict:' || e.context_strict END"
		imported = "e.imported_from"
	}
	if version >= 8 {
		failureKind = "e.failure_kind"
	}
	return context, imported, failureKind
}

// readQualityGroups counts the attempts of each group in SQL, ordered by
// requirement source and by the recording time of each group's first attempt, so
// attempts are not materialized for groups that are not listed.
func readQualityGroups(ctx context.Context, conn *sql.Conn, version int) ([]QualityCheck, []qualityGroup, error) {
	contextColumn, _, _ := qualityColumns(version)
	filter := ""
	if version >= 6 {
		filter = " AND r.retired = 0 AND c.retired = 0"
	}
	rows, err := conn.QueryContext(ctx, `
		SELECT c.id, coalesce(r.external_id, 'local:' || r.id), coalesce(c.external_id, 'local:' || c.id), e.profile, e.selector, e.revision,
		       `+contextColumn+` AS context, count(*),
		       sum(e.result = 'PASSED'), sum(e.result = 'FAILED'), sum(e.result = 'TIMEOUT'), sum(e.result = 'ERROR'),
		       min(e.recorded_at || printf('%020d', e.id)), r.source, r.line, r.id, c.line
		FROM verification_evidence e
		JOIN criterion c ON c.id = e.criterion_id
		JOIN requirement r ON r.id = c.requirement_id
		WHERE context <> ''`+filter+`
		GROUP BY c.id, e.profile, e.selector, e.revision, context`)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	type checkKey struct {
		criterion                   int64
		profile, selector, revision string
	}
	// order sorts groups as the attempts were listed before: by requirement source,
	// criterion, profile and selector, then by each group's first attempt.
	type order struct {
		source          string
		requirementLine int
		requirement     int64
		criterionLine   int
		first           string
	}
	var checks []QualityCheck
	var groups []qualityGroup
	var orders []order
	contexts := make(map[checkKey]int)
	for rows.Next() {
		var group qualityGroup
		var check QualityCheck
		var key order
		if err := rows.Scan(&group.criterion, &check.Requirement, &check.Criterion, &group.profile, &group.selector, &group.revision,
			&group.context, &check.Attempts, &check.Passed, &check.Failed, &check.Timeouts, &check.Errors,
			&key.first, &key.source, &key.requirementLine, &key.requirement, &key.criterionLine); err != nil {
			return nil, nil, err
		}
		orders = append(orders, key)
		check.Profile, check.Selector, check.Revision = group.profile, group.selector, group.revision
		check.Context = fingerprint(group.context)[:12]
		check.Skipped = check.Attempts - check.Passed - check.Failed - check.Timeouts - check.Errors
		check.Evidence = []QualityAttempt{}
		contexts[checkKey{group.criterion, group.profile, group.selector, group.revision}]++
		checks = append(checks, check)
		groups = append(groups, group)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	for i, group := range groups {
		checks[i].Contexts = contexts[checkKey{group.criterion, group.profile, group.selector, group.revision}]
	}
	positions := make([]int, len(checks))
	for i := range positions {
		positions[i] = i
	}
	slices.SortFunc(positions, func(a, b int) int {
		x, y := orders[a], orders[b]
		return cmp.Or(cmp.Compare(x.source, y.source), cmp.Compare(x.requirementLine, y.requirementLine),
			cmp.Compare(x.requirement, y.requirement), cmp.Compare(x.criterionLine, y.criterionLine),
			cmp.Compare(groups[a].criterion, groups[b].criterion), cmp.Compare(groups[a].profile, groups[b].profile),
			cmp.Compare(groups[a].selector, groups[b].selector), cmp.Compare(x.first, y.first))
	})
	sortedChecks := make([]QualityCheck, len(checks))
	sortedGroups := make([]qualityGroup, len(groups))
	for i, position := range positions {
		sortedChecks[i], sortedGroups[i] = checks[position], groups[position]
	}
	return sortedChecks, sortedGroups, nil
}

// readQualityAttempts fills in the attempts of the listed groups, oldest first.
func readQualityAttempts(ctx context.Context, conn *sql.Conn, version int, checks []*QualityCheck, groups []qualityGroup) error {
	contextColumn, imported, failureKind := qualityColumns(version)
	listed := make(map[qualityGroup]*QualityCheck, len(checks))
	var criteria []int64
	seen := make(map[int64]bool)
	for i, group := range groups {
		if !seen[group.criterion] {
			seen[group.criterion] = true
			criteria = append(criteria, group.criterion)
		}
		listed[group] = checks[i]
	}
	for start := 0; start < len(criteria); start += historyBatch {
		batch := criteria[start:min(start+historyBatch, len(criteria))]
		args := make([]any, len(batch))
		for i, id := range batch {
			args[i] = id
		}
		rows, err := conn.QueryContext(ctx, `
			SELECT e.criterion_id, e.profile, e.selector, e.revision, `+contextColumn+`,
			       e.id, e.result, `+failureKind+`, e.recorded_at, `+imported+`
			FROM verification_evidence e WHERE e.criterion_id IN (`+placeholders(len(args))+`)
			ORDER BY e.criterion_id, e.recorded_at, e.id`, args...)
		if err != nil {
			return err
		}
		for rows.Next() {
			var group qualityGroup
			var attempt QualityAttempt
			if err := rows.Scan(&group.criterion, &group.profile, &group.selector, &group.revision, &group.context,
				&attempt.ID, &attempt.Result, &attempt.FailureKind, &attempt.Recorded, &attempt.ImportedFrom); err != nil {
				rows.Close()
				return err
			}
			if check := listed[group]; check != nil {
				check.Evidence = append(check.Evidence, attempt)
			}
		}
		if err := rows.Err(); err != nil {
			return err
		}
	}
	return nil
}

// readAllQualityGroups groups every attempt in one ordered pass. --all lists every
// group, so reading the attempts with the counts is cheaper than counting first.
func readAllQualityGroups(ctx context.Context, conn *sql.Conn, version int) ([]QualityCheck, error) {
	contextColumn, imported, failureKind := qualityColumns(version)
	filter := ""
	if version >= 6 {
		filter = " WHERE r.retired = 0 AND c.retired = 0"
	}
	rows, err := conn.QueryContext(ctx, `
		SELECT coalesce(r.external_id, 'local:' || r.id), coalesce(c.external_id, 'local:' || c.id), e.profile, e.selector, e.revision,
		       `+contextColumn+`, e.id, e.result, `+failureKind+`, e.recorded_at, `+imported+`
		FROM verification_evidence e
		JOIN criterion c ON c.id = e.criterion_id
		JOIN requirement r ON r.id = c.requirement_id`+filter+`
		ORDER BY r.source, r.line, r.id, c.line, c.id, e.profile, e.selector, e.recorded_at, e.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	type groupKey struct{ requirement, criterion, profile, selector, revision, context string }
	type checkKey struct{ requirement, criterion, profile, selector, revision string }
	var checks []QualityCheck
	index := make(map[groupKey]int)
	contexts := make(map[checkKey]int)
	for rows.Next() {
		var key groupKey
		var attempt QualityAttempt
		if err := rows.Scan(&key.requirement, &key.criterion, &key.profile, &key.selector, &key.revision, &key.context,
			&attempt.ID, &attempt.Result, &attempt.FailureKind, &attempt.Recorded, &attempt.ImportedFrom); err != nil {
			return nil, err
		}
		if key.context == "" {
			continue
		}
		at, ok := index[key]
		if !ok {
			at = len(checks)
			index[key] = at
			contexts[checkKey{key.requirement, key.criterion, key.profile, key.selector, key.revision}]++
			checks = append(checks, QualityCheck{
				Requirement: key.requirement, Criterion: key.criterion, Profile: key.profile, Selector: key.selector,
				Revision: key.revision, Context: fingerprint(key.context)[:12], Evidence: []QualityAttempt{},
			})
		}
		check := &checks[at]
		check.Attempts++
		switch attempt.Result {
		case "PASSED":
			check.Passed++
		case "FAILED":
			check.Failed++
		case "TIMEOUT":
			check.Timeouts++
		case "ERROR":
			check.Errors++
		default:
			check.Skipped++
		}
		check.Evidence = append(check.Evidence, attempt)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range checks {
		check := &checks[i]
		check.Contexts = contexts[checkKey{check.Requirement, check.Criterion, check.Profile, check.Selector, check.Revision}]
	}
	return checks, nil
}
