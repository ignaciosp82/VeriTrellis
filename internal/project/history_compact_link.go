package project

import (
	"context"
	"database/sql"
	"errors"
)

// One group per complete compact run. Local integer keys keep random UIDs
// and project/run strings out of the per-observation table and its index.
// The process ID is the first compatibility record, even on a timeout.
// Unobserved cases have no link, so their view columns stay NULL.
const compactLinkDDL = `
CREATE TABLE history_compact_group (
 id INTEGER PRIMARY KEY REFERENCES verification_evidence(id),
 project TEXT NOT NULL, run TEXT NOT NULL, UNIQUE(project,run),
 FOREIGN KEY(project,run) REFERENCES history_run
);
CREATE TABLE history_compact_link (
 id INTEGER PRIMARY KEY REFERENCES verification_evidence(id),
 process INTEGER NOT NULL REFERENCES history_compact_group(id),
 result INTEGER NOT NULL REFERENCES verification_evidence(id)
);
CREATE INDEX history_compact_process ON history_compact_link(process);
DROP VIEW history_automated;
CREATE VIEW history_automated AS
 SELECT e.*, coalesce(l.project,g.project) AS history_project,
 coalesce(l.run,g.run) AS history_run, coalesce(l.process,p.evidence_uid) AS history_process,
 coalesce(l.result,r.evidence_uid) AS history_result
 FROM verification_evidence e
 LEFT JOIN history_evidence_link l ON l.uid=e.evidence_uid
 LEFT JOIN history_compact_link c ON c.id=e.id
 LEFT JOIN history_compact_group g ON g.id=c.process
 LEFT JOIN verification_evidence p ON p.id=g.id
 LEFT JOIN verification_evidence r ON r.id=c.result;
PRAGMA user_version=16;`

type compactLink struct{ id, result int64 }

func storeCompactLinks(ctx context.Context, conn *sql.Conn, key historyKey, process int64, links []compactLink) error {
	if err := historyWriteOne(conn.ExecContext(ctx, "INSERT INTO history_compact_group VALUES(?,?,?)", process, key.Project, key.Run)); err != nil {
		return err
	}
	batch := historyInsertBatch{table: "history_compact_link", tuple: "(?,?,?)"}
	for _, link := range links {
		if err := batch.add(ctx, conn, 0, link.id, process, link.result); err != nil {
			return err
		}
	}
	return batch.flush(ctx, conn)
}

var errCompactLinks = errors.New("inconsistent compact history links")

func validateCompactLinks(ctx context.Context, conn *sql.Conn, key historyKey, h historyModel) error {
	revision := h.Scopes[h.CurrentScope].Revision
	var process int64
	var uid string
	if err := conn.QueryRowContext(ctx, `SELECT g.id,
 CASE WHEN typeof(p.evidence_uid)='text' AND length(CAST(p.evidence_uid AS BLOB)) BETWEEN 1 AND ? THEN p.evidence_uid END
 FROM history_compact_group g JOIN verification_evidence p ON p.id=g.id
 WHERE g.project=? AND g.run=? AND p.revision=?`, historyMaxKey, key.Project, key.Run, revision).Scan(&process, &uid); err != nil {
		return err
	}
	if len(h.Processes) != 1 || h.Processes[uid].RunID != key.Run {
		return errCompactLinks
	}
	// The two primary keys and unique evidence UIDs guarantee at most one
	// row per UID. Left joins make missing originals fail Scan, even if a
	// damaged database also contains extra links.
	var maxSelector int
	for _, observed := range h.Results {
		maxSelector = max(maxSelector, len(observed.CaseID))
	}
	rows, err := conn.QueryContext(ctx, `SELECT
 CASE WHEN typeof(e.evidence_uid)='text' AND length(CAST(e.evidence_uid AS BLOB)) BETWEEN 1 AND ? THEN e.evidence_uid END,
 CASE WHEN typeof(r.evidence_uid)='text' AND length(CAST(r.evidence_uid AS BLOB)) BETWEEN 1 AND ? THEN r.evidence_uid END,
 CASE WHEN length(CAST(e.selector AS BLOB))<=? THEN e.selector END,
 CASE WHEN e.revision=? AND length(CAST(e.result AS BLOB))<=7 THEN e.result END
 FROM history_compact_link c
 LEFT JOIN verification_evidence e ON e.id=c.id
 LEFT JOIN verification_evidence r ON r.id=c.result
 WHERE c.process=? LIMIT ?`, historyMaxKey, historyMaxKey, maxSelector, revision, process, len(h.Evidence)+1)
	if err != nil {
		return err
	}
	defer rows.Close()
	count := 0
	for rows.Next() {
		var evidence, result, selector, outcome string
		if err := rows.Scan(&evidence, &result, &selector, &outcome); err != nil {
			return err
		}
		observed := h.Results[result]
		if h.Evidence[evidence].ResultID != result || observed.ProcessID != uid || observed.CaseID != selector || observed.Outcome != outcome {
			return errCompactLinks
		}
		count++
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if count != len(h.Evidence) {
		return errCompactLinks
	}
	return nil
}
