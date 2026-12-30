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

type linkShape struct {
	index, result                             int
	selector, requirement, criterion, profile string
	hashes                                    historyContext
}

func validateCompactLinks(ctx context.Context, conn *sql.Conn, key historyKey, h historyModel, packed *compactRead) error {
	revision := h.Scopes[h.CurrentScope].Revision
	var process int64
	var uid string
	if err := conn.QueryRowContext(ctx, `SELECT g.id,
 CASE WHEN typeof(p.evidence_uid)='text' AND octet_length(p.evidence_uid) BETWEEN 1 AND ? THEN p.evidence_uid END
 FROM history_compact_group g JOIN verification_evidence p ON p.id=g.id
 WHERE g.project=? AND g.run=? AND p.revision=? AND p.imported_from=''`, historyMaxKey, key.Project, key.Run, revision).Scan(&process, &uid); err != nil {
		return err
	}
	if len(h.Processes) != 1 || h.Processes[uid].RunID != key.Run {
		return errCompactLinks
	}
	// The two primary keys and unique evidence UIDs guarantee at most one
	// row per UID. Left joins make missing originals fail Scan, even if a
	// damaged database also contains extra links.
	// Compare logical IDs, never mutable titles, source paths or active
	// membership. Bound every projected value by the verified snapshot.
	var maxSelector, maxRequirement, maxCriterion, maxProfile, maxHash int
	for _, observed := range h.Results {
		maxSelector = max(maxSelector, len(observed.CaseID))
	}
	for _, c := range h.Criteria {
		maxRequirement = max(maxRequirement, len(c.RequirementID))
		maxCriterion = max(maxCriterion, len(c.CriterionID))
	}
	for _, p := range h.Profiles {
		maxProfile = max(maxProfile, len(p.Name))
	}
	for _, c := range h.Contexts {
		maxHash = max(maxHash, len(c.Approval), len(c.Portable), len(c.Strict))
	}
	rows, err := conn.QueryContext(ctx, `SELECT
 CASE WHEN typeof(e.evidence_uid)='text' AND octet_length(e.evidence_uid) BETWEEN 1 AND ?1 THEN e.evidence_uid END,
 CASE WHEN c.result=c.id THEN '' ELSE (
   SELECT r.evidence_uid FROM verification_evidence r WHERE r.id=c.result
   AND typeof(r.evidence_uid)='text' AND octet_length(r.evidence_uid) BETWEEN 1 AND ?1
 ) END,
 CASE WHEN octet_length(e.selector)<=?2 THEN e.selector END,
 CASE WHEN e.revision=?3 AND e.imported_from='' AND octet_length(e.result)<=7 THEN e.result END,
 CASE WHEN octet_length(q.external_id)<=?4 OR q.external_id IS NULL THEN coalesce(q.external_id,'local:'||q.id) END,
 CASE WHEN octet_length(t.external_id)<=?5 OR t.external_id IS NULL THEN coalesce(t.external_id,'local:'||t.id) END,
 CASE WHEN octet_length(e.profile)<=?6 THEN e.profile END,
 CASE WHEN octet_length(e.plan_hash)<=?7 THEN e.plan_hash END,
 CASE WHEN octet_length(e.context_portable)<=?7 THEN e.context_portable END,
 CASE WHEN octet_length(e.context_strict)<=?7 THEN e.context_strict END
 FROM history_compact_link c
 LEFT JOIN verification_evidence e ON e.id=c.id
 LEFT JOIN criterion t ON t.id=e.criterion_id
 LEFT JOIN requirement q ON q.id=t.requirement_id
 WHERE c.process=?8 LIMIT ?9`, historyMaxKey, maxSelector, revision, maxRequirement, maxCriterion, maxProfile, maxHash, process, len(h.Evidence)+1)
	if err != nil {
		return err
	}
	defer rows.Close()
	count := 0
	var evidence, result, selector, outcome string
	var requirement, criterion, profile string
	var hashes historyContext
	for rows.Next() {
		if err := rows.Scan(&evidence, &result, &selector, &outcome, &requirement, &criterion, &profile,
			&hashes.Approval, &hashes.Portable, &hashes.Strict); err != nil {
			return err
		}
		// Only self-links return an empty string. Missing or invalid
		// result UIDs yield SQL NULL and fail the string scan above.
		if result == "" {
			result = evidence
		}
		// SQLite need not deliver rows in process order. Use the batch
		// only when the current UID proves the position, otherwise
		// validate by identity below. Never retain attempt values.
		if packed != nil && count < len(packed.links) {
			want := &packed.links[count]
			a := &packed.attempts
			if evidence == a.UIDs[want.index] {
				if result != a.UIDs[want.result] || outcome != a.Outcomes[want.index] ||
					selector != want.selector || requirement != want.requirement ||
					criterion != want.criterion || profile != want.profile || hashes != want.hashes {
					return errCompactLinks
				}
				count++
				continue
			}
		}
		link := h.Evidence[evidence]
		observed := h.Results[result]
		if link.ResultID != result || observed.ProcessID != uid || observed.CaseID != selector || observed.Outcome != outcome {
			return errCompactLinks
		}
		c := h.Criteria[link.CriterionVersion]
		p := h.Profiles[h.Mappings[link.MappingVersion].ProfileVersion]
		if link.Imported || c.RequirementID != requirement || c.CriterionID != criterion ||
			p.Name != profile || h.Contexts[link.ContextVersion] != hashes {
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
