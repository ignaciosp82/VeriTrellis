package project

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
)

type RequirementDetails struct {
	rowID    int64
	ID       string             `json:"id"`
	Title    string             `json:"title"`
	Body     string             `json:"body,omitempty"`
	Source   string             `json:"source"`
	Line     int                `json:"line"`
	Tests    []TestLink         `json:"tests,omitempty"`
	Files    []string           `json:"files,omitempty"`
	Tasks    []TaskLink         `json:"tasks,omitempty"`
	Criteria []CriterionDetails `json:"criteria"`
}

type CriterionDetails struct {
	rowID          int64
	ID             string               `json:"id"`
	Title          string               `json:"title"`
	Body           string               `json:"body,omitempty"`
	Line           int                  `json:"line"`
	Tests          []TestLink           `json:"tests,omitempty"`
	Files          []string             `json:"files,omitempty"`
	Tasks          []TaskLink           `json:"tasks,omitempty"`
	Evidence       []HistoricalEvidence `json:"evidence_history,omitempty"`
	ManualSources  []string             `json:"manual_sources,omitempty"`
	ManualEvidence []ManualEvidence     `json:"manual_history,omitempty"`
}

type HistoricalEvidence struct {
	evidenceType, origin string
	ID                   int64  `json:"id"`
	Result               string `json:"result"`
	Revision             string `json:"revision"`
	Selector             string `json:"selector"`
	Recorded             string `json:"recorded_at"`
	ImportedFrom         string `json:"imported_from,omitempty"`
	FailureKind          string `json:"failure_kind,omitempty"`
	// Scan is the normalized dependency scan behind native scanner evidence.
	Scan *ScanSummary `json:"scan,omitempty"`
	// Mutation is the normalized report behind mutation testing evidence.
	Mutation          *MutationSummary `json:"mutation,omitempty"`
	profile, planHash string
	exitCode          *int
	durationMS        int64
	uid               string
	contextPortable   string
	contextStrict     string
}

type TestLink struct {
	Selector string `json:"selector"`
	Source   string `json:"source"`
}

type TaskLink struct {
	ID         string   `json:"id"`
	Title      string   `json:"title"`
	Source     string   `json:"source,omitempty"`
	Files      []string `json:"files,omitempty"`
	DeclaredIn string   `json:"declared_in"`
	LinkedFrom []string `json:"linked_from"`
}

func externalOrLocalID(external string, rowID int64) string {
	if external != "" {
		return external
	}
	return localPrefix + strconv.FormatInt(rowID, 10)
}

// localPrefix marks the ID of an item that has none in its source. The number
// belongs to one database and can name another item elsewhere.
const localPrefix = "local:"

// MappingID is the ID that mapping files use for the requirement in every
// copy of the project.
func (item RequirementDetails) MappingID() string {
	if strings.HasPrefix(item.ID, localPrefix) {
		return item.Source + "#" + item.Title
	}
	return item.ID
}

// MappingID is the ID that mapping files use for the criterion within its
// requirement. Import rejects two criteria with the same heading.
func (criterion CriterionDetails) MappingID() string {
	if strings.HasPrefix(criterion.ID, localPrefix) {
		return criterion.Title
	}
	return criterion.ID
}

// InspectRequirement reads imported data and resolves the project's configured test links.
func InspectRequirement(ctx context.Context, root, id string) (RequirementDetails, error) {
	cfg, exists, err := loadConfiguration(filepath.Join(root, ConfigFile), filepath.Base(root))
	if err != nil {
		return RequirementDetails{}, err
	}
	if !exists {
		return RequirementDetails{}, errors.New("initialize the project with vt init first")
	}
	result, err := readRequirementHistory(ctx, root, cfg.Storage.Database, id, false)
	if err != nil {
		return RequirementDetails{}, err
	}
	if err := resolveTestLinks(root, cfg.Paths.Mappings, &result); err != nil {
		return RequirementDetails{}, err
	}
	return result, nil
}

func readRequirementHistory(ctx context.Context, root, database, id string, includeRetired bool) (RequirementDetails, error) {
	var result RequirementDetails
	err := withHistoryReader(ctx, root, database, func(conn *sql.Conn, version int) error {
		item, err := readRequirement(ctx, conn, id, version >= 6 && !includeRetired)
		if err != nil {
			return err
		}
		result = item
		return readCriterionHistory(ctx, conn, version, result.Criteria)
	})
	return result, err
}

func withHistoryReader(ctx context.Context, root, database string, read func(*sql.Conn, int) error) error {
	db, err := openReadOnlyDatabase(root, database)
	if err != nil {
		return fmt.Errorf("open project database: %w", err)
	}
	defer db.Close()
	return databaseTransaction(ctx, db, false, func(conn *sql.Conn) error {
		version, err := databaseVersion(ctx, conn, false)
		if err != nil {
			return err
		}
		if version < 2 {
			return errors.New("import requirements with vt requirements import --apply first")
		}
		return read(conn, version)
	})
}

func readCriterionHistory(ctx context.Context, conn *sql.Conn, version int, criteria []CriterionDetails) error {
	pointers := make([]*CriterionDetails, len(criteria))
	for i := range criteria {
		pointers[i] = &criteria[i]
	}
	return readHistories(ctx, conn, version, pointers)
}

// readHistories reads the automated and manual evidence of many criteria with a few
// queries instead of two per criterion. With revisions, only evidence recorded at
// one of them is read.
func readHistories(ctx context.Context, conn *sql.Conn, version int, criteria []*CriterionDetails, revisions ...string) error {
	if version >= 3 {
		if err := readEvidence(ctx, conn, criteria, version, revisions...); err != nil {
			return err
		}
	}
	if version >= 4 {
		return readManualEvidence(ctx, conn, criteria, version, revisions...)
	}
	return nil
}

// historyBatch bounds the criteria of one evidence query below SQLite's parameter limit.
const historyBatch = 500

// historyBatches splits criteria into groups for one IN query each. Every group maps the
// row IDs it queries, in its parameter order, to the criteria that receive their evidence.
func historyBatches(criteria []*CriterionDetails) []map[int64][]*CriterionDetails {
	var batches []map[int64][]*CriterionDetails
	for start := 0; start < len(criteria); start += historyBatch {
		batch := make(map[int64][]*CriterionDetails)
		for _, criterion := range criteria[start:min(start+historyBatch, len(criteria))] {
			batch[criterion.rowID] = append(batch[criterion.rowID], criterion)
		}
		batches = append(batches, batch)
	}
	return batches
}

// revisionFilter restricts an evidence query to revisions, when any are given, and
// returns the query arguments: the criterion IDs, then the revisions.
func revisionFilter(ids []any, revisions []string) (string, []any) {
	if len(revisions) == 0 {
		return "", ids
	}
	return " AND revision IN (" + placeholders(len(revisions)) + ")", append(ids, anySlice(revisions)...)
}

func batchIDs(batch map[int64][]*CriterionDetails) []any {
	ids := make([]any, 0, len(batch))
	for id := range batch {
		ids = append(ids, id)
	}
	return ids
}

func requirementHeader(ctx context.Context, conn *sql.Conn, id string, activeOnly, brief bool) (RequirementDetails, error) {
	var result RequirementDetails
	filter := activeFilter(activeOnly)
	columns := "body, source, line"
	if brief {
		columns = "'', '', 0"
	}
	err := conn.QueryRowContext(ctx, `
		SELECT id, coalesce(external_id, 'local:' || id), title, `+columns+`
		FROM requirement WHERE (external_id = ? OR (external_id IS NULL AND 'local:' || id = ?))`+filter, id, id).
		Scan(&result.rowID, &result.ID, &result.Title, &result.Body, &result.Source, &result.Line)
	if errors.Is(err, sql.ErrNoRows) {
		return RequirementDetails{}, fmt.Errorf("unknown requirement %q", id)
	}
	return result, err
}

func readRequirement(ctx context.Context, conn *sql.Conn, id string, activeOnly bool) (RequirementDetails, error) {
	filter := activeFilter(activeOnly)
	result, err := requirementHeader(ctx, conn, id, activeOnly, false)
	if err != nil {
		return RequirementDetails{}, err
	}
	rows, err := conn.QueryContext(ctx, `
		SELECT id, coalesce(external_id, ''), title, body, line
		FROM criterion WHERE requirement_id = ?`+filter+` ORDER BY line, id`, result.rowID)
	if err != nil {
		return RequirementDetails{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var criterion CriterionDetails
		if err := rows.Scan(&criterion.rowID, &criterion.ID, &criterion.Title, &criterion.Body, &criterion.Line); err != nil {
			return RequirementDetails{}, err
		}
		criterion.ID = externalOrLocalID(criterion.ID, criterion.rowID)
		result.Criteria = append(result.Criteria, criterion)
	}
	return result, rows.Err()
}

// readEvidence lists evidence newest first by recording time. Imported records keep the
// exporter's time, so row IDs alone would let an older bundle override a newer local run.
// Schema 10 indexes criterion, time and ID, so each batch is read in index order without a sort.
func readEvidence(ctx context.Context, conn *sql.Conn, criteria []*CriterionDetails, version int, revisions ...string) error {
	columns := "'unclassified', 'unknown', '', '', '', '', '', '', ''"
	switch {
	case version >= 11:
		columns = "evidence_type, evidence_origin, evidence_uid, context_portable, context_strict, imported_from, failure_kind, scan_json, mutation_json"
	case version >= 9:
		columns = "evidence_type, evidence_origin, evidence_uid, context_portable, context_strict, imported_from, failure_kind, scan_json, ''"
	case version >= 8:
		columns = "evidence_type, evidence_origin, evidence_uid, context_portable, context_strict, imported_from, failure_kind, '', ''"
	case version >= 7:
		columns = "evidence_type, evidence_origin, evidence_uid, context_portable, context_strict, imported_from, '', '', ''"
	case version >= 5:
		columns = "evidence_type, evidence_origin, '', '', '', '', '', '', ''"
	}
	table := "verification_evidence"
	if version >= 14 && version < 16 {
		table = "history_automated"
	}
	for _, batch := range historyBatches(criteria) {
		ids := batchIDs(batch)
		filter, args := revisionFilter(ids, revisions)
		rows, err := conn.QueryContext(ctx, `
			SELECT criterion_id, id, result, revision, selector, recorded_at, profile, plan_hash, exit_code, duration_ms, `+columns+`
			FROM `+table+` WHERE criterion_id IN (`+placeholders(len(ids))+`)`+filter+`
			ORDER BY criterion_id, recorded_at DESC, id DESC`, args...)
		if err != nil {
			return err
		}
		for rows.Next() {
			var criterion int64
			var evidence HistoricalEvidence
			var scan, mutation string
			if err := rows.Scan(&criterion, &evidence.ID, &evidence.Result, &evidence.Revision, &evidence.Selector, &evidence.Recorded,
				&evidence.profile, &evidence.planHash, &evidence.exitCode, &evidence.durationMS, &evidence.evidenceType, &evidence.origin,
				&evidence.uid, &evidence.contextPortable, &evidence.contextStrict, &evidence.ImportedFrom, &evidence.FailureKind, &scan, &mutation); err != nil {
				rows.Close()
				return err
			}
			if err := evidence.decodeSummaries(scan, mutation); err != nil {
				rows.Close()
				return err
			}
			for _, target := range batch[criterion] {
				target.Evidence = append(target.Evidence, evidence)
			}
		}
		if err := rows.Err(); err != nil {
			return err
		}
	}
	return nil
}

func (e *HistoricalEvidence) decodeSummaries(scan, mutation string) error {
	var err error
	if e.Scan, err = decodeScan(scan); err != nil {
		return fmt.Errorf("evidence %d has an unreadable scan summary: %w", e.ID, err)
	}
	if e.Mutation, err = decodeMutation(mutation); err != nil {
		return fmt.Errorf("evidence %d has an unreadable mutation summary: %w", e.ID, err)
	}
	return nil
}
