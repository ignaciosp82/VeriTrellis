package project

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// executeGroup owns the write transaction spanning revalidation, execution
// and publication. A non-nil result slice counts an attempted launch even
// when a later storage error rolls back both projections.
func executeGroup(ctx context.Context, group []VerificationPlan, shared *SharedRuns) ([]VerificationResult, error) {
	plan := group[0]
	db, err := openDatabase(plan.Root, plan.database, false)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	var results []VerificationResult
	var capture *historyCapture
	err = databaseTransaction(ctx, db, true, func(conn *sql.Conn) error {
		current, err := currentPlans(ctx, group)
		if err != nil {
			return err
		}
		started := time.Now()
		var process VerificationResult
		process, results, err = runVerificationGroup(ctx, current)
		if err != nil {
			return err
		}
		revision, err := cleanRevision(ctx, plan.Root, plan.database)
		if err != nil {
			return fmt.Errorf("outcome %s was not recorded: %w", process.Outcome, err)
		}
		if revision != plan.Revision {
			return fmt.Errorf("outcome %s was not recorded because the revision changed", process.Outcome)
		}
		_, cfg, err := verificationConfiguration(plan.Root)
		if err != nil {
			return err
		}
		if err := migrate(ctx, conn, cfg.Project.Name); err != nil {
			return err
		}
		selection := current
		if shared != nil {
			capture = shared.history
			selection = shared.plans
		}
		if capture == nil {
			capture, err = beginHistoryCapture(ctx, conn, cfg, selection, started)
			if err != nil {
				return err
			}
		}
		return capture.recordGroup(ctx, conn, cfg, current, process, results)
	})
	if err == nil && shared != nil {
		shared.history = capture
		capture.recorded += len(group)
	}
	return results, err
}

// recordGroup writes both views under the caller's lock. Never re-run a
// command on a write failure or advance the capture before commit.
func (c *historyCapture) recordGroup(ctx context.Context, conn *sql.Conn, cfg configuration, plans []VerificationPlan, process VerificationResult, results []VerificationResult) error {
	facts := make([]capturedEvidence, len(plans))
	for i, item := range plans {
		portable, strict := item.contextHashes(cfg.Profiles[item.Profile])
		facts[i].context = historyContext{item.Approval, portable, strict}
	}
	if err := insertGroupEvidence(ctx, conn, plans, results, facts); err != nil {
		return err
	}
	return c.store(ctx, conn, plans, process, results, facts)
}
