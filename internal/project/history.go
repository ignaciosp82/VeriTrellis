package project

import (
	"cmp"
	"context"
	"database/sql"
	"slices"
)

type RequirementHistory struct {
	Requirement string         `json:"requirement"`
	Title       string         `json:"title"`
	Entries     []HistoryEntry `json:"entries"`
}

type HistoryEntry struct {
	ID             int64  `json:"evidence_id"`
	Kind           string `json:"kind"`
	Criterion      string `json:"criterion"`
	Revision       string `json:"revision"`
	Recorded       string `json:"recorded_at"`
	Result         string `json:"result"`
	FailureKind    string `json:"failure_kind,omitempty"`
	PreviousResult string `json:"previous_result,omitempty"`
	Profile        string `json:"profile,omitempty"`
	Selector       string `json:"selector,omitempty"`
	Author         string `json:"author,omitempty"`
	ImportedFrom   string `json:"imported_from,omitempty"`
}

// ReadVerificationHistory reads recorded outcomes independently of the current verification context.
func ReadVerificationHistory(ctx context.Context, root, id string) (RequirementHistory, error) {
	root, cfg, err := verificationConfiguration(root)
	if err != nil {
		return RequirementHistory{}, err
	}
	var history RequirementHistory
	err = withHistoryReader(ctx, root, cfg.Storage.Database, func(conn *sql.Conn, version int) error {
		if version >= 11 {
			item, err := requirementHeader(ctx, conn, id, false, true)
			if err != nil {
				return err
			}
			history = RequirementHistory{Requirement: item.ID, Title: item.Title, Entries: []HistoryEntry{}}
			return history.readEntries(ctx, conn, item.rowID)
		}
		item, err := readRequirement(ctx, conn, id, false)
		if err != nil {
			return err
		}
		history = RequirementHistory{Requirement: item.ID, Title: item.Title, Entries: []HistoryEntry{}}
		if err := readCriterionHistory(ctx, conn, version, item.Criteria); err != nil {
			return err
		}
		history.appendLegacyEntries(item)
		return nil
	})
	if err != nil {
		return RequirementHistory{}, err
	}
	slices.SortFunc(history.Entries, func(a, b HistoryEntry) int {
		return cmp.Or(cmp.Compare(a.Recorded, b.Recorded), cmp.Compare(a.Kind, b.Kind), cmp.Compare(a.ID, b.ID))
	})
	type checkKey struct{ kind, criterion, profile, selector string }
	previous := make(map[checkKey]string)
	for i := range history.Entries {
		entry := &history.Entries[i]
		key := checkKey{entry.Kind, entry.Criterion, entry.Profile, entry.Selector}
		entry.PreviousResult = previous[key]
		previous[key] = entry.Result
	}
	return history, nil
}

func (history *RequirementHistory) appendLegacyEntries(item RequirementDetails) {
	for _, criterion := range item.Criteria {
		for _, evidence := range criterion.Evidence {
			history.Entries = append(history.Entries, HistoryEntry{
				ID: evidence.ID, Kind: "automated", Criterion: criterion.ID, Revision: evidence.Revision,
				Recorded: evidence.Recorded, Result: evidence.Result, FailureKind: evidence.FailureKind, Profile: evidence.profile, Selector: evidence.Selector,
				ImportedFrom: evidence.ImportedFrom,
			})
		}
		for _, review := range criterion.ManualEvidence {
			history.Entries = append(history.Entries, HistoryEntry{
				ID: review.ID, Kind: "manual", Criterion: criterion.ID, Revision: review.Revision,
				Recorded: review.Recorded, Result: review.Result, Author: review.Author,
				ImportedFrom: review.ImportedFrom,
			})
		}
	}
}

// Since schema 11 all history fields live on the evidence rows, including
// compact attempts. Do not fetch commands, contexts or manual descriptions.
// The caller orders both streams together, independent of SQLite's scan order.
func (history *RequirementHistory) readEntries(ctx context.Context, conn *sql.Conn, requirement int64) error {
	rows, err := conn.QueryContext(ctx, `
		SELECT coalesce(nullif(c.external_id,''),'local:'||c.id), e.id, e.revision, e.recorded_at,
		       e.result, e.imported_from, e.failure_kind, e.profile, e.selector, e.scan_json, e.mutation_json,
		       e.evidence_uid, e.exit_code, e.duration_ms
		FROM criterion c JOIN verification_evidence e ON e.criterion_id=c.id
		WHERE c.requirement_id=?`, requirement)
	if err != nil {
		return err
	}
	defer rows.Close()
	// Scan UID and numeric fields even though the CLI hides them. This keeps
	// NULL identities and invalid numeric data from silently passing validation.
	var scan, mutation, uid string
	var exitCode *int
	var duration int64
	entry := HistoryEntry{Kind: "automated"}
	for rows.Next() {
		if err := rows.Scan(&entry.Criterion, &entry.ID, &entry.Revision, &entry.Recorded, &entry.Result, &entry.ImportedFrom,
			&entry.FailureKind, &entry.Profile, &entry.Selector, &scan, &mutation, &uid, &exitCode, &duration); err != nil {
			return err
		}
		evidence := HistoricalEvidence{ID: entry.ID}
		if err := evidence.decodeSummaries(scan, mutation); err != nil {
			return err
		}
		history.Entries = append(history.Entries, entry)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	reviews, err := conn.QueryContext(ctx, `
		SELECT coalesce(nullif(c.external_id,''),'local:'||c.id), m.id, m.revision, m.recorded_at,
		       m.result, m.imported_from, m.author, m.evidence_uid
		FROM criterion c JOIN manual_evidence m ON m.criterion_id=c.id
		WHERE c.requirement_id=?`, requirement)
	if err != nil {
		return err
	}
	defer reviews.Close()
	entry = HistoryEntry{Kind: "manual"}
	for reviews.Next() {
		if err := reviews.Scan(&entry.Criterion, &entry.ID, &entry.Revision, &entry.Recorded, &entry.Result, &entry.ImportedFrom, &entry.Author, &uid); err != nil {
			return err
		}
		history.Entries = append(history.Entries, entry)
	}
	return reviews.Err()
}
