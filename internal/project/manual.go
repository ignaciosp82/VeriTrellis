package project

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
)

type ManualReview struct {
	Requirement, Criterion, Author, Description, Result string
}

type ManualEvidence struct {
	ID           int64  `json:"id"`
	Revision     string `json:"revision"`
	Author       string `json:"author"`
	Description  string `json:"description"`
	Result       string `json:"result"`
	Recorded     string `json:"recorded_at"`
	ImportedFrom string `json:"imported_from,omitempty"`
	contextHash  string
	uid          string
}

// AddManualEvidence records an explicit review of a configured manual criterion.
func AddManualEvidence(ctx context.Context, root string, review ManualReview) (ManualEvidence, error) {
	review.Author = strings.TrimSpace(review.Author)
	review.Description = strings.TrimSpace(review.Description)
	review.Result = strings.ToUpper(strings.TrimSpace(review.Result))
	if review.Requirement == "" || review.Criterion == "" || review.Author == "" || review.Description == "" {
		return ManualEvidence{}, errors.New("requirement, criterion, author and description are required")
	}
	if review.Result != "PASSED" && review.Result != "FAILED" {
		return ManualEvidence{}, errors.New("manual result must be passed or failed")
	}
	root, cfg, err := verificationConfiguration(root)
	if err != nil {
		return ManualEvidence{}, err
	}
	db, err := openDatabase(root, cfg.Storage.Database, false)
	if err != nil {
		return ManualEvidence{}, fmt.Errorf("open project database: %w", err)
	}
	defer db.Close()
	evidence := ManualEvidence{Author: review.Author, Description: review.Description, Result: review.Result}
	err = databaseTransaction(ctx, db, true, func(conn *sql.Conn) error {
		version, err := databaseVersion(ctx, conn, false)
		if err != nil {
			return err
		}
		if version < 2 {
			return errors.New("import requirements with vt requirements import --apply first")
		}
		revision, err := cleanRevision(ctx, root, cfg.Storage.Database)
		if err != nil {
			return err
		}
		item, err := readRequirement(ctx, conn, review.Requirement, version >= 6)
		if err != nil {
			return err
		}
		if err := resolveTestLinks(root, cfg.Paths.Mappings, &item); err != nil {
			return err
		}
		index := slices.IndexFunc(item.Criteria, func(c CriterionDetails) bool { return c.ID == review.Criterion })
		if index < 0 {
			return fmt.Errorf("unknown criterion %q for requirement %q", review.Criterion, item.ID)
		}
		criterion := item.Criteria[index]
		if len(criterion.ManualSources) == 0 {
			return fmt.Errorf("criterion %q is not configured for manual review", criterion.ID)
		}
		items, err := scanRequirements(root, cfg.Paths.Specifications, cfg.Paths.Importer)
		if err != nil {
			return err
		}
		if !matchesSource(items, item, criterion) {
			return errors.New("the imported criterion differs from its source; apply the requirements import again")
		}
		current, err := cleanRevision(ctx, root, cfg.Storage.Database)
		if err != nil || current != revision {
			return errors.New("Git worktree changed during the review; retry on a clean revision")
		}
		if version < schemaVersion {
			if err := migrate(ctx, conn, cfg.Project.Name); err != nil {
				return err
			}
		}
		evidence.Revision = current
		evidence.contextHash = manualFingerprint(item, criterion)
		return conn.QueryRowContext(ctx, `
			INSERT INTO manual_evidence (criterion_id, revision, context_hash, author, description, result, evidence_uid)
			VALUES (?, ?, ?, ?, ?, ?, lower(hex(randomblob(16)))) RETURNING id, recorded_at`,
			criterion.rowID, evidence.Revision, evidence.contextHash, evidence.Author, evidence.Description, evidence.Result).
			Scan(&evidence.ID, &evidence.Recorded)
	})
	return evidence, err
}

func manualFingerprint(item RequirementDetails, criterion CriterionDetails) string {
	return fingerprint(struct {
		Requirement, RequirementTitle, RequirementBody, Criterion, Title, Body, Source string
		ManualSources                                                                  []string
	}{
		Requirement:      item.ID,
		RequirementTitle: item.Title,
		RequirementBody:  item.Body,
		Criterion:        criterion.ID,
		Title:            criterion.Title,
		Body:             criterion.Body,
		Source:           item.Source,
		ManualSources:    criterion.ManualSources,
	})
}

func readManualEvidence(ctx context.Context, conn *sql.Conn, criteria []*CriterionDetails, version int, revisions ...string) error {
	columns := "'', ''"
	if version >= 7 {
		columns = "evidence_uid, imported_from"
	}
	table := "manual_evidence"
	if version >= 14 {
		table = "history_manual"
	}
	for _, batch := range historyBatches(criteria) {
		ids := batchIDs(batch)
		filter, args := revisionFilter(ids, revisions)
		rows, err := conn.QueryContext(ctx, `
			SELECT criterion_id, id, revision, context_hash, author, description, result, recorded_at, `+columns+`
			FROM `+table+` WHERE criterion_id IN (`+placeholders(len(ids))+`)`+filter+`
			ORDER BY criterion_id, recorded_at DESC, id DESC`, args...)
		if err != nil {
			return err
		}
		for rows.Next() {
			var criterion int64
			var evidence ManualEvidence
			if err := rows.Scan(&criterion, &evidence.ID, &evidence.Revision, &evidence.contextHash, &evidence.Author,
				&evidence.Description, &evidence.Result, &evidence.Recorded, &evidence.uid, &evidence.ImportedFrom); err != nil {
				rows.Close()
				return err
			}
			for _, target := range batch[criterion] {
				target.ManualEvidence = append(target.ManualEvidence, evidence)
			}
		}
		if err := rows.Err(); err != nil {
			return err
		}
	}
	return nil
}
