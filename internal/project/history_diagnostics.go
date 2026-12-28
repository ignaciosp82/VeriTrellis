package project

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// HistoryDiagnostics describes committed local runs. Partial execution does
// not imply pending transfer. SQLite has neither a remote nor a sync queue.
type HistoryDiagnostics struct {
	Provider       string `json:"provider"`
	SchemaVersion  int    `json:"schema_version"`
	Runs           int64  `json:"runs"`
	PartialRuns    int64  `json:"partial_runs"`
	SyncSupported  bool   `json:"sync_supported"`
	PendingRecords *int64 `json:"pending_records"`
	*HistoryStorage
}

// HistoryStorage counts project payloads only, except for DatabaseBytes,
// which includes all projects, indexes, free pages and compatibility data.
type HistoryStorage struct {
	Definitions             int64 `json:"definitions"`
	DefinitionReferences    int64 `json:"definition_references"`
	Facts                   int64 `json:"facts"`
	LogicalBytes            int64 `json:"logical_bytes"`
	DeduplicationSavedBytes int64 `json:"deduplication_saved_bytes"`
	CompressionSavedBytes   int64 `json:"compression_saved_bytes"`
	StoredBytes             int64 `json:"stored_bytes"`
	DatabaseBytes           int64 `json:"database_bytes"`
}

func ReadHistoryDiagnostics(ctx context.Context, root string, stats bool) (HistoryDiagnostics, error) {
	root, cfg, err := verificationConfiguration(root)
	if err != nil {
		return HistoryDiagnostics{}, err
	}
	db, err := openReadOnlyDatabase(root, cfg.Storage.Database)
	if err != nil {
		return HistoryDiagnostics{}, err
	}
	defer db.Close()
	d := HistoryDiagnostics{Provider: "sqlite"}
	if stats {
		d.HistoryStorage = &HistoryStorage{}
	}
	err = databaseTransaction(ctx, db, false, func(conn *sql.Conn) error {
		v, err := databaseVersion(ctx, conn, false)
		if err != nil {
			return err
		}
		if v < 13 {
			return fmt.Errorf("history unavailable for schema %d", v)
		}
		d.SchemaVersion = v
		project := cfg.Project.ID
		if project == "" {
			if err := conn.QueryRowContext(ctx, "SELECT CASE WHEN length(CAST(uid AS BLOB))<=? THEN uid END FROM history_local_project WHERE id=1", historyMaxKey).Scan(&project); err != nil {
				return err
			}
		}
		if err := historyKeys(project); err != nil {
			return err
		}
		if err := d.scanRuns(ctx, conn, project); err != nil {
			return err
		}
		if stats {
			return d.finishStorage(ctx, conn, project)
		}
		return nil
	})
	if err != nil {
		return HistoryDiagnostics{}, err
	}
	return d, nil
}

func (d *HistoryDiagnostics) scanRuns(ctx context.Context, conn *sql.Conn, project string) error {
	rows, err := conn.QueryContext(ctx, `SELECT CASE WHEN length(CAST(run AS BLOB))<=? THEN run END,CASE WHEN typeof(metadata)='blob' THEN length(metadata) END
 FROM history_run WHERE project=? ORDER BY run`, historyMaxKey, project)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		key := historyKey{Project: project}
		var size int64
		if err := rows.Scan(&key.Run, &size); err != nil {
			return err
		}
		h, err := readHistoryHeader(ctx, conn, key)
		if err != nil {
			return err
		}
		d.Runs++
		if h.run.Partial {
			d.PartialRuns++
		}
		if d.HistoryStorage != nil {
			d.LogicalBytes += size
			if err := d.measureRun(ctx, conn, key, h); err != nil {
				return err
			}
		}
	}
	return rows.Err()
}

var errHistoryAccounting = errors.New("inconsistent history storage accounting")

// Match the run's logical budget (payloads plus IDs), without loading facts
// or decompressing their bodies. This is not a payload integrity check.
func (s *HistoryStorage) measureRun(ctx context.Context, conn *sql.Conn, key historyKey, h historyHeader) error {
	rows, err := conn.QueryContext(ctx, `
 SELECT 0,length(CAST(id AS BLOB)),length(payload),
 CASE WHEN typeof(payload)='blob' AND length(payload)<=? THEN substr(payload,1,?) END
 FROM history_fact WHERE project=? AND run=?
 UNION ALL
 SELECT 1,length(CAST(r.id AS BLOB)),CASE WHEN typeof(d.payload)='blob' THEN length(d.payload) END,NULL
 FROM history_run_definition r LEFT JOIN history_definition d USING(project,kind,id)
 WHERE r.project=? AND r.run=?
 LIMIT ?`, historyMaxPayload, historyBlockHeader, key.Project, key.Run, key.Project, key.Run, h.records+1)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var shared bool
		var id, stored int
		var prefix []byte
		if err := rows.Scan(&shared, &id, &stored, &prefix); err != nil {
			return err
		}
		if id < 1 || id > historyMaxKey || stored < 1 || stored > historyMaxPayload {
			return errHistoryLimit
		}
		raw := stored
		if shared {
			s.DefinitionReferences++
			s.DeduplicationSavedBytes += int64(raw)
		} else {
			raw, _, err = historyBlockSize(prefix, stored)
			if err != nil {
				return err
			}
			s.Facts++
			s.CompressionSavedBytes += int64(raw - stored)
		}
		h.records--
		h.bytes -= id + raw
		if h.records < 0 || h.bytes < 0 {
			return errHistoryAccounting
		}
		s.LogicalBytes += int64(raw)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if h.records != 0 || h.bytes != 0 {
		return errHistoryAccounting
	}
	return nil
}

func (s *HistoryStorage) finishStorage(ctx context.Context, conn *sql.Conn, project string) error {
	var facts, refs, distinctRefs, uniqueBytes int64
	err := conn.QueryRowContext(ctx, `SELECT count(*),coalesce(sum(length(payload)),0),
 (SELECT count(*) FROM history_fact WHERE project=?),
 (SELECT count(*) FROM history_run_definition WHERE project=?),
 (SELECT count(*) FROM (SELECT DISTINCT kind,id FROM history_run_definition WHERE project=?))
 FROM history_definition WHERE project=?`, project, project, project, project).Scan(&s.Definitions, &uniqueBytes, &facts, &refs, &distinctRefs)
	if err != nil {
		return err
	}
	// Every committed definition must be referenced. Do not silently include
	// stray objects left by an inconsistent database in savings estimates.
	if facts != s.Facts || refs != s.DefinitionReferences || s.Definitions != distinctRefs || uniqueBytes > s.DeduplicationSavedBytes {
		return errHistoryAccounting
	}
	s.DeduplicationSavedBytes -= uniqueBytes
	s.StoredBytes = s.LogicalBytes - s.DeduplicationSavedBytes - s.CompressionSavedBytes
	return conn.QueryRowContext(ctx, "SELECT page_count*page_size FROM pragma_page_count, pragma_page_size").Scan(&s.DatabaseBytes)
}
