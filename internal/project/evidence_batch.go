package project

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"strings"
)

const (
	evidenceColumns   = 18
	evidenceBatchRows = 999 / (evidenceColumns + automatedIDWidth)
	evidenceInsert    = `INSERT INTO verification_evidence
		(` + automatedIDColumn + `criterion_id,revision,selector,profile,plan_hash,environment_hash,command_json,result,exit_code,duration_ms,evidence_type,evidence_origin,
		 evidence_uid,context_portable,context_strict,failure_kind,scan_json,mutation_json) VALUES `
	evidenceTuple = "(" + automatedIDValue + "?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)"
)

// reserveEvidenceIDs requires the caller's BEGIN IMMEDIATE transaction.
// The caller inserts the whole range before any subsequent reservation.
func reserveEvidenceIDs(ctx context.Context, conn *sql.Conn, count int) (int64, error) {
	var last int64
	if err := conn.QueryRowContext(ctx, "SELECT coalesce(max(id),0) FROM verification_evidence").Scan(&last); err != nil {
		return 0, err
	}
	if count <= 0 || last < 0 || last > math.MaxInt64-int64(count) {
		return 0, errors.New("automated evidence ID range exhausted")
	}
	return last + 1, nil
}

// insertGroupEvidence runs inside the same transaction as the history snapshot.
// A single large report can exceed the batch byte target and travels alone.
func insertGroupEvidence(ctx context.Context, conn *sql.Conn, plans []VerificationPlan, results []VerificationResult, facts []capturedEvidence) error {
	if len(plans) != len(results) || len(results) != len(facts) {
		return errors.New("inconsistent evidence batch")
	}
	// Large groups touch thousands of distinct index pages. Keep the dirty
	// working set in this connection's cache without relaxing durability.
	if len(plans) >= 256 {
		if _, err := conn.ExecContext(ctx, "PRAGMA cache_size=-16384"); err != nil {
			return err
		}
	}
	var first int64
	if shortHistoryKey && len(plans) > 0 {
		var err error
		first, err = reserveEvidenceIDs(ctx, conn, len(plans))
		if err != nil {
			return err
		}
	}
	capacity := min(len(plans), evidenceBatchRows)
	args := make([]any, 0, capacity*(evidenceColumns+automatedIDWidth))
	pending := make(map[string]int, capacity)
	size := 0
	flush := func() error {
		n := len(pending)
		if n == 0 {
			return nil
		}
		query := evidenceInsert + strings.Repeat(evidenceTuple+",", n-1) + evidenceTuple + " RETURNING id,evidence_uid"
		rows, err := conn.QueryContext(ctx, query, args...)
		if err != nil {
			return err
		}
		if err := assignEvidenceIDs(rows, pending, results); err != nil {
			return err
		}
		clear(args)
		args = args[:0]
		size = 0
		return nil
	}
	for i, item := range plans {
		argv := item.Command
		if item.Docker != nil {
			argv = item.DisplayCommand()
		}
		command, err := json.Marshal(argv)
		if err != nil {
			return err
		}
		kind, origin := item.evidenceSource()
		result, hashes := results[i], facts[i].context
		var token [16]byte
		rand.Read(token[:])
		uid := hex.EncodeToString(token[:])
		values := [evidenceColumns]any{
			item.criterionID, item.Revision, item.Selector, item.Profile, item.Approval, item.EnvironmentHash, string(command),
			result.Outcome, result.ExitCode, result.Duration.Milliseconds(), kind, origin,
			uid, hashes.Portable, hashes.Strict, result.FailureKind, encodeScan(result.Scan), encodeMutation(result.Mutation),
		}
		bytes := 0
		for _, v := range values {
			if s, ok := v.(string); ok {
				bytes += len(s)
			}
		}
		if len(pending) == evidenceBatchRows || size+bytes > historyBatchBytes {
			if err := flush(); err != nil {
				return err
			}
		}
		if _, exists := pending[uid]; exists {
			return errors.New("duplicate verification evidence UID")
		}
		facts[i].uid = uid
		pending[uid] = i
		if shortHistoryKey {
			args = append(args, first+int64(i))
		}
		args = append(args, values[:]...)
		size += bytes
	}
	return flush()
}

// SQLite does not guarantee RETURNING order. Each preassigned UID must appear
// exactly once, including when a trigger ignores an insert without an error.
func assignEvidenceIDs(rows *sql.Rows, pending map[string]int, results []VerificationResult) error {
	defer rows.Close()
	for rows.Next() {
		var uid string
		var id int64
		if err := rows.Scan(&id, &uid); err != nil {
			return err
		}
		i, ok := pending[uid]
		if !ok {
			return errors.New("unexpected verification evidence UID")
		}
		results[i].ID = id
		delete(pending, uid)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if len(pending) != 0 {
		return errors.New("incomplete verification evidence batch")
	}
	return nil
}
