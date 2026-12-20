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
	var checks []QualityCheck
	err = databaseTransaction(ctx, db, false, func(conn *sql.Conn) error {
		version, err := databaseVersion(ctx, conn, false)
		if err != nil {
			return err
		}
		if version < 3 {
			return errors.New("the project database has no recorded evidence; run vt requirements import and vt verify first")
		}
		checks, err = readQualityGroups(ctx, conn, version)
		return err
	})
	if err != nil {
		return TestQuality{}, err
	}
	quality := TestQuality{MinimumAttempts: minimum, All: all, Counts: map[string]int{}, Checks: []QualityCheck{}}
	for _, status := range qualityOrder {
		quality.Counts[status] = 0
	}
	for _, check := range checks {
		check.Status = qualityStatus(check, minimum)
		quality.Counts[check.Status]++
		if all || check.listed() {
			quality.Checks = append(quality.Checks, check)
		}
	}
	slices.SortStableFunc(quality.Checks, func(a, b QualityCheck) int {
		return cmp.Compare(slices.Index(qualityOrder, a.Status), slices.Index(qualityOrder, b.Status))
	})
	return quality, nil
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

// readQualityGroups groups attempts by check (criterion, profile and selector),
// revision and execution context, ordered by requirement source and recording time.
func readQualityGroups(ctx context.Context, conn *sql.Conn, version int) ([]QualityCheck, error) {
	// Local evidence matches its plan hash, which covers the command, executable,
	// platform and environment. Bundles carry no plan or environment, so imported
	// evidence is compared by its strict context: platform, executable and image.
	contextColumn, imported, failureKind := "e.plan_hash", "''", "''"
	if version >= 7 {
		contextColumn = "CASE WHEN e.imported_from = '' THEN e.plan_hash WHEN e.context_strict = '' THEN '' ELSE 'strict:' || e.context_strict END"
		imported = "e.imported_from"
	}
	if version >= 8 {
		failureKind = "e.failure_kind"
	}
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
