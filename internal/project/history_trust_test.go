package project

import (
	"crypto/ed25519"
	"crypto/sha256"
	"strings"
	"testing"
	"time"
)

func TestHistoryOfficialEligibility(t *testing.T) {
	pub, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	digest := func(s string) string { return strings.Repeat(s, 64) }
	recorded := historyContext{Approval: digest("a"), Portable: digest("b"), Strict: digest("c")}
	c := historyClaims{Schema: historyEnvelopeV1, Project: "project", Run: "run", Attempt: 1,
		Source: digest("1"), Snapshot: digest("2"), Origin: "workflow", Signer: "ci", Scope: digest("3"),
		Config: digest("4"), Mappings: digest("5"), Context: definitionID("project", recorded), Results: digest("6")}
	sign := func(claims historyClaims) *historyEnvelope {
		t.Helper()
		e, err := signHistory(claims, key)
		if err != nil {
			t.Fatal(err)
		}
		return &e
	}
	signed := sign(c)
	fp := sha256.Sum256(pub)
	for _, mode := range []string{"", matchStrict, matchPortable} {
		t.Run("mode="+mode, func(t *testing.T) {
			p := officialHistoryPolicy{project: c.Project, keys: historySigners{c.Project: {"ci": pub, "alias": pub}},
				allowed: map[historyAuthority]historyFingerprint{{"ci", "workflow"}: fp, {"alias", "workflow"}: fp},
				timing:  historyTiming{asOf: time.Unix(30, 0), events: map[historyFingerprint][]historyKeyEvent{fp: {{keyActive, time.Unix(1, 0)}}}, receipts: map[[32]byte]time.Time{signed.receiptID(): time.Unix(10, 0)}}, mode: mode}
			if err := p.eligible(c, signed, recorded, recorded); err != nil {
				t.Fatal(err)
			}
			deny := func(reason string, policy officialHistoryPolicy, claims historyClaims, e *historyEnvelope, r, current historyContext) {
				t.Helper()
				if policy.eligible(claims, e, r, current) == nil {
					t.Errorf("accepted %s", reason)
				}
			}
			deny("local", p, c, nil, recorded, recorded)
			deny("unsigned", p, c, &historyEnvelope{}, recorded, recorded)
			deny("missing context", p, c, signed, recorded, historyContext{})
			changed := recorded
			changed.Strict = digest("d")
			if (p.eligible(c, signed, recorded, changed) == nil) != (mode == matchPortable) {
				t.Fatal("wrong context mode")
			}
			deny("substituted context", p, c, signed, changed, changed)
			changed.Portable = digest("e")
			deny("stale context", p, c, signed, recorded, changed)
			stale := c
			stale.Attempt++
			deny("old attempt", p, stale, signed, recorded, recorded)
			stale = c
			stale.Source = digest("7")
			deny("old source", p, stale, signed, recorded, recorded)
			other := c
			other.Origin = "unapproved"
			otherEnvelope := sign(other)
			p.timing.receipts[otherEnvelope.receiptID()] = time.Unix(10, 0)
			deny("unauthorized workflow", p, other, otherEnvelope, recorded, recorded)
			replacement, secret, err := ed25519.GenerateKey(nil)
			if err != nil {
				t.Fatal(err)
			}
			replacementEnvelope, err := signHistory(c, secret)
			if err != nil {
				t.Fatal(err)
			}
			swapped := p
			swapped.keys = historySigners{c.Project: {"ci": replacement}}
			swapped.timing.events[sha256.Sum256(replacement)] = []historyKeyEvent{{keyActive, time.Unix(1, 0)}}
			if replacementEnvelope.receiptID() == signed.receiptID() {
				t.Fatal("receipt did not bind signature")
			}
			swapped.timing.receipts[replacementEnvelope.receiptID()] = time.Unix(10, 0)
			deny("replacement inherited alias grant", swapped, c, &replacementEnvelope, recorded, recorded)
			swapped.allowed = map[historyAuthority]historyFingerprint{{"ci", "workflow"}: sha256.Sum256(replacement)}
			if err := swapped.eligible(c, &replacementEnvelope, recorded, recorded); err != nil {
				t.Fatal(err)
			}
			bad := p
			bad.allowed = nil
			deny("trusted key without authority", bad, c, signed, recorded, recorded)
			bad = p
			bad.project = "other"
			deny("wrong project", bad, c, signed, recorded, recorded)
			bad = p
			bad.keys = historySigners{"other": {"ci": pub}}
			deny("foreign key", bad, c, signed, recorded, recorded)
			bad = p
			bad.mode = "unknown"
			deny("unknown mode", bad, c, signed, recorded, recorded)
			bad = p
			bad.timing.events = nil
			deny("missing revocation state", bad, c, signed, recorded, recorded)
			alias := c
			alias.Signer = "alias"
			aliasEnvelope := sign(alias)
			p.timing.receipts[aliasEnvelope.receiptID()] = time.Unix(10, 0)
			if err := p.eligible(alias, aliasEnvelope, recorded, recorded); err != nil {
				t.Fatal(err)
			}
			p.timing.events[fp] = append(p.timing.events[fp], historyKeyEvent{keyRevoked, time.Unix(20, 0)})
			deny("revocation", p, c, signed, recorded, recorded)
			deny("revoked alias", p, alias, aliasEnvelope, recorded, recorded)
		})
	}
}
