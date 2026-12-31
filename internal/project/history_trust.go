package project

import (
	"crypto/sha256"
	"errors"
)

// The provider resolves this policy at decision time from protected state.
// A trusted verification key alone does not grant official CI authority.
type officialHistoryPolicy struct {
	project string
	keys    historySigners
	allowed map[historyAuthority]bool
	revoked map[[sha256.Size]byte]bool
	mode    string
}

type historyAuthority struct{ signer, origin string }

var errHistoryIneligible = errors.New("history is ineligible for official use")

// expected comes from the current protected selection and checked objects,
// never the candidate manifest. A nil envelope represents local evidence.
// Eligibility does not determine whether the signed results passed.
func (p officialHistoryPolicy) eligible(expected historyClaims, envelope *historyEnvelope, recorded, current historyContext) error {
	if envelope == nil || p.revoked == nil || p.project != expected.Project || !p.allowed[historyAuthority{expected.Signer, expected.Origin}] {
		return errHistoryIneligible
	}
	key := p.keys[p.project][expected.Signer]
	if p.revoked[sha256.Sum256(key)] || envelope.verify(expected, p.keys) != nil {
		return errHistoryIneligible
	}
	// Bind the context used for comparison to this exact signed project.
	if definitionID(p.project, recorded) != expected.Context {
		return errHistoryIneligible
	}
	var actual, want string
	switch p.mode {
	case "", matchStrict:
		actual, want = recorded.Strict, current.Strict
	case matchPortable:
		actual, want = recorded.Portable, current.Portable
	default:
		return errHistoryIneligible
	}
	if !historyDigest.MatchString(actual) || actual != want {
		return errHistoryIneligible
	}
	return nil
}
