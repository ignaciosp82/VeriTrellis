package project

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestHistoryKeyLifecycle(t *testing.T) {
	at := func(n int64) time.Time { return time.Unix(n, 0).UTC() }
	digest := strings.Repeat("a", 64)
	context := historyContext{Strict: digest}
	claims := historyClaims{Schema: historyEnvelopeV1, Project: "p", Run: "r", Attempt: 1, Origin: "workflow",
		Source: digest, Snapshot: digest, Scope: digest, Config: digest, Mappings: digest, Context: definitionID("p", context), Results: digest}
	policy := officialHistoryPolicy{project: "p", keys: historySigners{"p": {}}, allowed: make(map[historyAuthority]historyFingerprint),
		timing: historyTiming{asOf: at(50), events: make(map[historyFingerprint][]historyKeyEvent), receipts: make(map[[32]byte]time.Time)}}
	type publication struct {
		claims   historyClaims
		envelope historyEnvelope
		key      historyFingerprint
	}
	issue := func(alias string, activated, published int64) publication {
		t.Helper()
		pub, key, err := ed25519.GenerateKey(nil)
		if err != nil {
			t.Fatal(err)
		}
		c := claims
		c.Signer = alias
		e, err := signHistory(c, key)
		if err != nil {
			t.Fatal(err)
		}
		fp := sha256.Sum256(pub)
		policy.keys["p"][alias] = pub
		policy.allowed[historyAuthority{alias, c.Origin}] = fp
		policy.timing.events[fp] = []historyKeyEvent{{keyActive, at(activated)}}
		policy.timing.receipts[e.receiptID()] = at(published)
		return publication{c, e, fp}
	}
	check := func(label string, p officialHistoryPolicy, r publication, want error) {
		t.Helper()
		if err := p.eligible(r.claims, &r.envelope, context, context); !errors.Is(err, want) {
			t.Fatalf("%s: got %v, want %v", label, err, want)
		}
	}
	old := issue("old", 10, 19)
	next := issue("new", 20, 20)
	check("active", policy, old, nil)
	events := policy.timing.events
	events[old.key] = append(events[old.key], historyKeyEvent{keyRetired, at(20)})
	check("retired historical", policy, old, nil)
	check("replacement activation", policy, next, nil)
	for _, tc := range []struct {
		name string
		when time.Time
		want error
	}{
		{"zero", time.Time{}, errHistoryQuarantined},
		{"before activation", at(9), errHistoryQuarantined},
		{"activation", at(10), nil},
		{"just before retirement", at(20).Add(-time.Nanosecond), nil},
		{"retirement", at(20), errHistoryQuarantined},
		{"backdated run published late", at(21), errHistoryQuarantined},
		{"future", at(51), errHistoryQuarantined},
	} {
		p := policy
		p.timing.receipts = map[[32]byte]time.Time{old.envelope.receiptID(): tc.when}
		check(tc.name, p, old, tc.want)
	}
	p := policy
	p.timing.receipts = map[[32]byte]time.Time{next.envelope.receiptID(): at(19)}
	check("receipt for another envelope", p, old, errHistoryQuarantined)
	check("replacement before activation", p, next, errHistoryQuarantined)
	p.timing.receipts = nil
	check("no receipts", p, next, errHistoryQuarantined)
	p = policy
	p.timing.asOf = time.Time{}
	check("missing checkpoint", p, next, errHistoryQuarantined)
	p.timing.asOf = at(19)
	check("future event", p, next, errHistoryQuarantined)
	for _, bad := range [][]historyKeyEvent{
		nil, {{keyActive, time.Time{}}}, {{keyRetired, at(1)}}, {{99, at(1)}},
		{{keyActive, at(10)}, {keyRetired, at(9)}},
		{{keyActive, at(10)}, {keyRetired, at(10)}},
		{{keyActive, at(10)}, {keyRetired, at(20)}, {keyActive, at(30)}},
	} {
		p := policy
		p.timing.events = map[historyFingerprint][]historyKeyEvent{old.key: bad}
		check("invalid lifecycle", p, old, errHistoryQuarantined)
	}
	events[old.key] = append(events[old.key], historyKeyEvent{keyRevoked, at(30)})
	before := slices.Clone(events[old.key])
	signature := bytes.Clone(old.envelope.Signature)
	manifest := bytes.Clone(old.envelope.Manifest)
	check("retroactive revocation", policy, old, errHistoryQuarantined)
	check("unaffected replacement", policy, next, nil)
	if !slices.Equal(events[old.key], before) || !bytes.Equal(signature, old.envelope.Signature) || !bytes.Equal(manifest, old.envelope.Manifest) || !policy.timing.receipts[old.envelope.receiptID()].Equal(at(19)) {
		t.Fatal("quarantine modified audit history")
	}
}
