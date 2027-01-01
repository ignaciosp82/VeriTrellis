package project

import (
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestHistorySecurityAudit(t *testing.T) {
	const secret = "SENTINEL_PRIVATE_TOKEN"
	var events []historyAuditEvent
	a := historyAudit{project: "p" + secret, actor: "alice@example.org", appendEvent: func(e historyAuditEvent) error { events = append(events, e); return nil }}
	now := time.Unix(100, 0)
	p := &memoryHistory{caps: sharedCaps}
	g := historyGrant{project: a.project, roles: roleReader}
	denied := g.authorize(t.Context(), p, a.project, manageAccess)
	if !errors.Is(denied, errHistoryDenied) {
		t.Fatal("missing permission accepted")
	}
	pub, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	digest := strings.Repeat("a", 64)
	claims := historyClaims{Schema: historyEnvelopeV1, Project: a.project, Run: secret, Attempt: 1, Origin: "workflow", Signer: "ci", Source: digest, Snapshot: digest, Scope: digest, Config: digest, Mappings: digest, Context: digest, Results: digest}
	envelope, err := signHistory(claims, key)
	if err != nil {
		t.Fatal(err)
	}
	keys := historySigners{a.project: {"ci": pub}}
	if err := envelope.verify(claims, keys); err != nil {
		t.Fatal(err)
	}
	envelope.Signature[0] ^= 1
	invalid := envelope.verify(claims, keys)
	if !errors.Is(invalid, errHistoryEnvelope) {
		t.Fatal("altered signature accepted")
	}
	for _, tc := range []struct {
		op     historyAction
		result error
		reason string
	}{
		{readSharedHistory, g.authorize(t.Context(), p, a.project, readSharedHistory), "authorized"},
		{manageAccess, denied, "permission_denied"},
		{auditPublication, nil, "authorized"},
		{auditVerification, invalid, "invalid_or_untrusted_signature"},
		{auditImport, errHistoryQuarantined, "quarantined"},
		{recoverStore, errors.New(secret), "operation_rejected"},
	} {
		before := len(events)
		err := a.record(now, tc.op, secret, tc.result)
		if (err == nil) != (tc.result == nil) || len(events) != before+1 {
			t.Fatal("wrong audit decision")
		}
		e := events[before]
		if e.Reason != tc.reason || (e.Decision == "allowed") != (err == nil) || !e.Time.Equal(now) || e.Operation == "" || !historyDigest.MatchString(e.Project) || !historyDigest.MatchString(e.Target) || !historyDigest.MatchString(e.Actor) {
			t.Fatal("invalid audit event")
		}
	}
	data, err := json.Marshal(events)
	if err != nil || strings.Contains(string(data), secret) || strings.Contains(string(data), a.actor) {
		t.Fatal("private audit data")
	}
	if a.record(now, 0, secret, nil) != errHistoryAudit {
		t.Fatal("unknown operation")
	}
	a.appendEvent = func(historyAuditEvent) error { return errors.New(secret) }
	if a.record(now, auditPublication, secret, nil) != errHistoryAudit {
		t.Fatal("sink error did not block publication")
	}
	a.appendEvent = nil
	if a.record(now, readSharedHistory, secret, nil) != errHistoryAudit {
		t.Fatal("missing sink")
	}
}
