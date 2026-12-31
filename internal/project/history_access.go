package project

import (
	"context"
	"errors"
	"strings"
)

type historyRoles uint8

const (
	roleReader historyRoles = 1 << iota
	rolePublisher
	roleReviewer
	roleMaintainer
	roleAdmin
	allHistoryRoles = roleReader | rolePublisher | roleReviewer | roleMaintainer | roleAdmin
)

// Providers resolve this grant from authenticated identity and current policy
// inside the operation's transaction. Never accept it from the caller.
type historyGrant struct {
	project                    string
	roles                      historyRoles
	agent, agentWritesApproved bool
}

type historyAction uint8

const (
	readSharedHistory historyAction = iota + 1
	appendAutomated
	appendReviews
	rebuildIndexes
	compactStore
	backupStore
	manageAccess
	applyRetention
	recoverStore
)

var errHistoryDenied = errors.New("history access denied")

func (g historyGrant) authorize(ctx context.Context, p historyReader, project string, action historyAction) error {
	if !sharedProject(project) || project != g.project || g.roles&^allHistoryRoles != 0 || (g.agent && action != readSharedHistory && !g.agentWritesApproved) {
		return errHistoryDenied
	}
	var role historyRoles
	required := authenticatedTransport | authorizedWrites
	switch action {
	case readSharedHistory:
		role = roleReader
		required = authenticatedTransport | authorizedReads
	case appendAutomated:
		role = rolePublisher
		required |= atomicPublication
	case appendReviews:
		role = roleReviewer
		required |= atomicPublication
	case rebuildIndexes, compactStore, backupStore:
		role = roleMaintainer
	case manageAccess, applyRetention, recoverStore:
		role = roleAdmin
	default:
		// No storage action grants editing, signing or official verification.
		return errHistoryDenied
	}
	if g.roles&role == 0 {
		return errHistoryDenied
	}
	return requireHistory(ctx, p, required)
}

func (g historyGrant) authorizePublication(ctx context.Context, p historyReader, key historyKey, h historyModel) error {
	if len(h.Reviews) > 0 {
		if err := g.authorize(ctx, p, key.Project, appendReviews); err != nil {
			return err
		}
	}
	// Empty invocations and selections without completed processes also
	// represent automated runs. Only a review-only envelope is exempt.
	if len(h.Reviews) == 0 || len(h.Runs[key.Run].Selection) > 0 || len(h.Processes) > 0 || len(h.Results) > 0 || len(h.Evidence) > 0 {
		if err := g.authorize(ctx, p, key.Project, appendAutomated); err != nil {
			return err
		}
	}
	return validateSnapshot(key, h)
}

// Generated workspace identities must never become shared namespaces.
func sharedProject(project string) bool {
	return historyKeys(project) == nil && !strings.HasPrefix(project, localPrefix) &&
		strings.TrimSpace(project) == project && !strings.ContainsAny(project, "\x00\r\n")
}
