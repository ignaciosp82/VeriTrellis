package project

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strings"
)

const historyEnvelopeV1 = "veritrellis.history/v1"

type historyClaims struct {
	Schema    string   `json:"schema"`
	Project   string   `json:"project"`
	Source    string   `json:"source_commit"`
	Snapshot  string   `json:"snapshot_commit"`
	Run       string   `json:"run"`
	Attempt   uint32   `json:"attempt"`
	Origin    string   `json:"ci_origin"`
	Signer    string   `json:"signer"`
	Scope     string   `json:"scope"`
	Config    string   `json:"configuration"`
	Mappings  string   `json:"mappings"`
	Context   string   `json:"context"`
	Results   string   `json:"results"`
	Artifacts []string `json:"artifacts"`
}

// JSON encodes both byte slices as standard base64.
type historyEnvelope struct {
	Manifest  []byte `json:"manifest"`
	Signature []byte `json:"signature"`
}

// Protected policy indexed by project, then signer. Never supplied by the envelope.
type historySigners map[string]map[string]ed25519.PublicKey

var (
	historyDigest      = regexp.MustCompile(`^[0-9a-f]{64}$`)
	errHistoryEnvelope = errors.New("invalid or untrusted signed history")
)

func (c historyClaims) canonical() ([]byte, error) {
	if !sharedProject(c.Project) || c.Schema != historyEnvelopeV1 || c.Attempt == 0 || !trustKeyName.MatchString(c.Signer) ||
		!commitID.MatchString(c.Source) || !commitID.MatchString(c.Snapshot) || len(c.Artifacts) > historyMaxRecords {
		return nil, errHistoryEnvelope
	}
	for _, id := range []string{c.Run, c.Origin} {
		if historyKeys(id) != nil || strings.TrimSpace(id) != id || strings.ContainsAny(id, "\x00\r\n") {
			return nil, errHistoryEnvelope
		}
	}
	for _, d := range []string{c.Scope, c.Config, c.Mappings, c.Context, c.Results} {
		if !historyDigest.MatchString(d) {
			return nil, errHistoryEnvelope
		}
	}
	c.Artifacts = append([]string{}, c.Artifacts...)
	slices.Sort(c.Artifacts)
	for i, d := range c.Artifacts {
		if !historyDigest.MatchString(d) || (i > 0 && d == c.Artifacts[i-1]) {
			return nil, errHistoryEnvelope
		}
	}
	return json.Marshal(c)
}

func historySigningInput(manifest []byte) []byte {
	return append([]byte("vt-history-envelope\x00"), manifest...)
}

func signHistory(c historyClaims, key ed25519.PrivateKey) (historyEnvelope, error) {
	if len(key) != ed25519.PrivateKeySize {
		return historyEnvelope{}, errHistoryEnvelope
	}
	data, err := c.canonical()
	if err != nil {
		return historyEnvelope{}, err
	}
	return historyEnvelope{data, ed25519.Sign(key, historySigningInput(data))}, nil
}

// Reconstruct expected claims from trusted CI identity and independently
// checked objects. Never derive them by decoding the received manifest.
func (e historyEnvelope) verify(expected historyClaims, policy historySigners) error {
	key := policy[expected.Project][expected.Signer]
	if len(key) != ed25519.PublicKeySize || len(e.Signature) != ed25519.SignatureSize {
		return errHistoryEnvelope
	}
	data, err := expected.canonical()
	if err != nil || !bytes.Equal(data, e.Manifest) || !ed25519.Verify(key, historySigningInput(data), e.Signature) {
		return errHistoryEnvelope
	}
	return nil
}
