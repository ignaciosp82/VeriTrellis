package project

import (
	"crypto/ed25519"
	"crypto/sha256"
	"strings"
	"testing"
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
	for _, mode := range []string{"", matchStrict, matchPortable} {
		t.Run("mode="+mode, func(t *testing.T) {
			p := officialHistoryPolicy{project: c.Project, keys: historySigners{c.Project: {"ci": pub, "alias": pub}},
				allowed: map[historyAuthority]bool{{"ci", "workflow"}: true, {"alias", "workflow"}: true},
				revoked: make(map[[sha256.Size]byte]bool), mode: mode}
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
			deny("unauthorized workflow", p, other, sign(other), recorded, recorded)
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
			bad.revoked = nil
			deny("missing revocation state", bad, c, signed, recorded, recorded)
			alias := c
			alias.Signer = "alias"
			aliasEnvelope := sign(alias)
			if err := p.eligible(alias, aliasEnvelope, recorded, recorded); err != nil {
				t.Fatal(err)
			}
			p.revoked[sha256.Sum256(pub)] = true
			deny("revocation", p, c, signed, recorded, recorded)
			deny("revoked alias", p, alias, aliasEnvelope, recorded, recorded)
		})
	}
}
