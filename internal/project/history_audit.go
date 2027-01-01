package project

import (
	"errors"
	"time"
)

// historyAuditEvent is a provider-side decision, not a proof of commit.
// The provider owns the append-only sink and binds it to its transaction.
type historyAuditEvent struct {
	Time      time.Time `json:"time"`
	Project   string    `json:"project"`
	Actor     string    `json:"actor"`
	Operation string    `json:"operation"`
	Target    string    `json:"target"`
	Decision  string    `json:"decision"`
	Reason    string    `json:"reason"`
}

const (
	auditPublication historyAction = 100 + iota
	auditVerification
	auditImport
)

var errHistoryAudit = errors.New("mandatory history audit unavailable")

type historyAudit struct {
	project, actor string
	appendEvent    func(historyAuditEvent) error
}

// Call after policy evaluation and before releasing data or committing.
// Never forward an arbitrary backend error or any untrusted identifier.
func (a historyAudit) record(now time.Time, op historyAction, target string, result error) error {
	operation := auditOperations[op]

	if operation == "" || a.appendEvent == nil || now.IsZero() || !sharedProject(a.project) || historyKeys(a.actor, target) != nil {
		return errHistoryAudit
	}
	e := historyAuditEvent{Time: now.UTC(), Project: objectID(a.project, "audit-project", 1, nil),
		Actor: objectID(a.project, "audit-actor", 1, []byte(a.actor)), Target: objectID(a.project, "audit-target", 1, []byte(target)), Operation: operation, Decision: "rejected"}
	switch {
	case result == nil:
		e.Decision = "allowed"
		e.Reason = "authorized"
	case errors.Is(result, errHistoryDenied):
		e.Reason = "permission_denied"
	case errors.Is(result, errHistoryEnvelope):
		e.Reason = "invalid_or_untrusted_signature"
	case errors.Is(result, errHistoryQuarantined):
		e.Reason = "quarantined"
	default:
		e.Reason = "operation_rejected"
	}
	if a.appendEvent(e) != nil {
		return errHistoryAudit
	}
	if result != nil {
		return errHistoryDenied
	}
	return nil
}

var auditOperations = map[historyAction]string{
	readSharedHistory: "read", appendAutomated: "append_automated", appendReviews: "append_review",
	rebuildIndexes: "rebuild_indexes", compactStore: "compact", backupStore: "backup",
	manageAccess: "manage_access", applyRetention: "retention", recoverStore: "recovery",
	auditPublication: "publication", auditVerification: "verify_signature", auditImport: "import",
}
