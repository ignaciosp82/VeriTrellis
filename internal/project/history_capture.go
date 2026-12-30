package project

import (
	"context"

	"database/sql"
	"fmt"
	"time"
)

// SharedRuns owns the immutable scope and selection for a single invocation.
// Advance recorded only after the group transaction commits.
type historyCapture struct {
	definitions historyModel
	invocation  historyInvocation
	checks      map[string]historyCheck
	recorded    int
}

type capturedEvidence struct {
	uid     string
	context historyContext
}

// Use the same key bounds for publication and diagnostics as for reads.
func historyProjectID(ctx context.Context, conn *sql.Conn, project string) (string, error) {
	if project == "" {
		if err := conn.QueryRowContext(ctx, `SELECT CASE WHEN typeof(uid)='text' AND length(CAST(uid AS BLOB)) BETWEEN 1 AND ? THEN uid ELSE '' END
 FROM history_local_project WHERE id=1`, historyMaxKey).Scan(&project); err != nil {
			return "", err
		}
	}
	if err := historyKeys(project); err != nil {
		return "", err
	}
	return project, nil
}

func beginHistoryCapture(ctx context.Context, conn *sql.Conn, cfg configuration, plans []VerificationPlan, started time.Time) (*historyCapture, error) {
	project, err := historyProjectID(ctx, conn, cfg.Project.ID)
	if err != nil {
		return nil, err
	}
	capture := &historyCapture{checks: make(map[string]historyCheck, len(plans))}
	h := &capture.definitions
	h.ProjectID = project
	rows, err := conn.QueryContext(ctx, `
 SELECT coalesce(r.external_id,'local:'||r.id),r.title,r.body,
 c.id,coalesce(c.external_id,'local:'||c.id),c.title,c.body
 FROM criterion c JOIN requirement r ON r.id=c.requirement_id
 WHERE r.retired=0 AND c.retired=0 ORDER BY c.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	members := make([]string, 0, len(plans))
	byRow := make(map[int64]string, len(plans))
	h.Criteria = make(versions[criterionVersion], len(plans))
	for rows.Next() {
		var req, title, body, id, ct, cb string
		var row int64
		if err := rows.Scan(&req, &title, &body, &row, &id, &ct, &cb); err != nil {
			return nil, err
		}
		parent := h.Requirements.retain(project, requirementVersion{req, fingerprint([2]string{title, body})})
		version := h.Criteria.retain(project, criterionVersion{req, parent, id, fingerprint([2]string{ct, cb})})
		byRow[row] = version
		members = append(members, version)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	revision := plans[0].Revision
	selection := make([]historyCheck, 0, len(plans))
	h.Mappings = make(versions[historyMapping], len(plans))
	profiles := make(map[string]string)
	for _, p := range plans {
		if _, ok := capture.checks[p.Approval]; ok {
			continue
		}
		cv := byRow[p.criterionID]
		c := h.Criteria[cv]
		if p.Revision != revision || p.Requirement != c.RequirementID || p.Criterion != c.CriterionID {
			return nil, fmt.Errorf("verification selection outside imported scope")
		}
		profile, exists := profiles[p.Profile]
		if !exists {
			profile = h.Profiles.retain(project, historyProfile{p.Profile, fingerprint(cfg.Profiles[p.Profile])})
			profiles[p.Profile] = profile
		}
		mapping := h.Mappings.retain(project, historyMapping{CriterionVersion: cv, ProfileVersion: profile, CaseID: p.Selector})
		check := historyCheck{cv, mapping, p.Selector}
		selection = append(selection, check)
		capture.checks[p.Approval] = check
	}
	// This is a snapshot of the active import, not a reconstruction of past imports.
	capture.invocation = startHistoryRun(project, "", selection, 1, started)
	scope := capture.invocation.ID
	if err := h.recordScope(scope, revision, members); err != nil {
		return nil, err
	}
	capture.invocation.Run.Scope = scope
	return capture, nil
}

func (c *historyCapture) store(ctx context.Context, conn *sql.Conn, plans []VerificationPlan, process VerificationResult, results []VerificationResult, facts []capturedEvidence) error {
	h := c.definitions
	key := historyKey{h.ProjectID, c.invocation.ID}
	run := c.invocation.Run
	run.Ended = time.Now().UTC()
	run.Partial = c.recorded+len(plans) < len(run.Selection)
	h.Runs = map[string]historyRun{key.Run: run}
	launch := historyProcess{RunID: key.Run, Duration: process.Duration, ExitCode: -1}
	if process.ExitCode != nil {
		launch.ExitCode = *process.ExitCode
	}
	processID := facts[0].uid
	launch.Checks = make([]historyCheck, 0, len(plans))
	h.Results = make(map[string]caseObservation, len(plans))
	h.Evidence = make(map[string]evidenceLink, len(plans))
	observed := make(map[string]string, len(plans))
	for i, p := range plans {
		check, ok := c.checks[p.Approval]
		if !ok {
			return fmt.Errorf("verification check outside approved selection")
		}
		launch.Checks = append(launch.Checks, check)
		if p.group != nil {
			if item, ok := process.cases[p.Selector]; !ok || item.missing {
				continue
			}
		}
		resultID := observed[check.CaseID]
		if resultID == "" {
			resultID = facts[i].uid
			observed[check.CaseID] = resultID
			h.Results[resultID] = caseObservation{ProcessID: processID, CaseID: check.CaseID, Outcome: results[i].Outcome}
		}
		version := h.Contexts.retain(key.Project, facts[i].context)
		h.Evidence[facts[i].uid] = evidenceLink{ResultID: resultID, CriterionVersion: check.CriterionVersion, MappingVersion: check.MappingVersion, ContextVersion: version}
	}
	h.Processes = map[string]historyProcess{processID: launch}
	if c.recorded == 0 && !run.Partial && len(plans) == len(run.Selection) && len(plans) >= compactMin {
		if written, err := writeCompact(ctx, conn, key, h, launch, results, facts); err != nil || written {
			return err
		}
	}
	if err := storeHistoryRun(ctx, conn, key, h, c.recorded > 0); err != nil {
		return err
	}
	return linkHistory(ctx, conn, key, h, false)
}
