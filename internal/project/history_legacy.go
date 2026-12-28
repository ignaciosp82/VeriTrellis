package project

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// Original evidence remains authoritative. Never manufacture a run from a
// timestamp, a local row number or a process ID resembling an evidence UID.
const historyLinkDDL = `
CREATE TABLE history_evidence_link (
 uid TEXT PRIMARY KEY REFERENCES verification_evidence(evidence_uid),
 project TEXT NOT NULL, run TEXT NOT NULL, process TEXT NOT NULL, result TEXT NOT NULL,
 evidence_kind TEXT NOT NULL DEFAULT 'evidence' CHECK(evidence_kind='evidence'),
 process_kind TEXT NOT NULL DEFAULT 'process' CHECK(process_kind='process'),
 result_kind TEXT NOT NULL DEFAULT 'result' CHECK(result_kind='result'),
 FOREIGN KEY(project,run,evidence_kind,uid) REFERENCES history_fact(project,run,kind,id),
 FOREIGN KEY(project,run,process_kind,process) REFERENCES history_fact(project,run,kind,id),
 FOREIGN KEY(project,run,result_kind,result) REFERENCES history_fact(project,run,kind,id)
) WITHOUT ROWID;
CREATE INDEX history_link_run ON history_evidence_link(project,run);
CREATE INDEX history_evidence_lookup ON history_fact(id) WHERE kind='evidence';
`

const historyViewsDDL = `
CREATE VIEW history_automated AS
 SELECT e.*, l.project AS history_project, l.run AS history_run,
 l.process AS history_process, l.result AS history_result
 FROM verification_evidence e LEFT JOIN history_evidence_link l ON l.uid=e.evidence_uid;
CREATE VIEW history_manual AS
 SELECT m.*, NULL AS history_project, NULL AS history_run,
 NULL AS history_process, NULL AS history_result FROM manual_evidence m;
PRAGMA user_version=14;`

func migrateHistoryLinks(ctx context.Context, conn *sql.Conn, previous int) error {
	if _, err := conn.ExecContext(ctx, historyLinkDDL); err != nil {
		return err
	}
	if previous == 13 {
		// Keyset traversal keeps only one validated run in memory. All reads and
		// writes use the caller's migration transaction, including DDL.
		var key historyKey
		where := ""
		args := []any{historyMaxKey, historyMaxKey}
		for {
			err := conn.QueryRowContext(ctx, `SELECT
 CASE WHEN typeof(project)='text' AND length(CAST(project AS BLOB)) BETWEEN 1 AND ? THEN project END,
 CASE WHEN typeof(run)='text' AND length(CAST(run AS BLOB)) BETWEEN 1 AND ? THEN run END
 FROM history_run`+where+` ORDER BY project,run LIMIT 1`, args...).Scan(&key.Project, &key.Run)
			if errors.Is(err, sql.ErrNoRows) {
				break
			}
			if err != nil {
				return err
			}
			where = " WHERE (project,run)>(?,?)"
			args = append(args[:2], key.Project, key.Run)
			h, err := loadHistoryRun(ctx, conn, key)
			if err != nil {
				return fmt.Errorf("read prior history: %w", err)
			}
			if err := linkHistory(ctx, conn, key, h, true); err != nil {
				return err
			}
		}
	}
	_, err := conn.ExecContext(ctx, historyViewsDDL)
	return err
}

func linkHistory(ctx context.Context, conn *sql.Conn, key historyKey, h historyModel, backfill bool) error {
	for uid, link := range h.Evidence {
		result := h.Results[link.ResultID]
		if backfill {
			if link.Imported {
				continue
			}
			// Historical titles may have changed. Check the original plan, logical
			// identities and outcome. Ambiguous or missing sources remain unlinked.
			c := h.Criteria[link.CriterionVersion]
			profile := h.Profiles[h.Mappings[link.MappingVersion].ProfileVersion]
			contextVersion := h.Contexts[link.ContextVersion]
			revision := h.Scopes[h.Runs[key.Run].Scope].Revision
			var matched int
			err := conn.QueryRowContext(ctx, `SELECT 1 FROM verification_evidence e
 JOIN criterion c ON c.id=e.criterion_id JOIN requirement r ON r.id=c.requirement_id
 WHERE e.evidence_uid=? AND e.imported_from='' AND e.revision=? AND e.selector=? AND e.profile=?
 AND e.plan_hash<>'' AND e.plan_hash=? AND e.context_portable=? AND e.context_strict=? AND e.result=?
 AND coalesce(r.external_id,'local:'||r.id)=? AND coalesce(c.external_id,'local:'||c.id)=?
 AND NOT EXISTS(SELECT 1 FROM history_fact WHERE kind='evidence' AND id=e.evidence_uid LIMIT 1 OFFSET 1)`,
				uid, revision, result.CaseID, profile.Name, contextVersion.Approval, contextVersion.Portable, contextVersion.Strict, result.Outcome, c.RequirementID, c.CriterionID).Scan(&matched)
			if errors.Is(err, sql.ErrNoRows) {
				continue
			}
			if err != nil {
				return err
			}
		}
		if err := historyWriteOne(conn.ExecContext(ctx, `INSERT INTO history_evidence_link(uid,project,run,process,result) VALUES(?,?,?,?,?)`, uid, key.Project, key.Run, result.ProcessID, link.ResultID)); err != nil {
			return err
		}
	}
	return nil
}
