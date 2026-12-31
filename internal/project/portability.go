package project

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

const (
	matchStrict   = "strict"
	matchPortable = "portable"

	publicKeyPrefix  = "ed25519:"
	privateKeyPrefix = "vt-ed25519-key:"
)

var trustKeyName = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)

// evidenceTrust is the committed policy that decides which bundles may be imported
// and how strictly imported evidence must match the local execution context.
type evidenceTrust struct {
	Match string            `toml:"match,omitempty"`
	Keys  map[string]string `toml:"keys,omitempty"`
}

func (cfg configuration) validateEvidence() error {
	switch cfg.Evidence.Trust.Match {
	case "", matchStrict, matchPortable:
	default:
		return fmt.Errorf("evidence.trust.match must be %q or %q", matchStrict, matchPortable)
	}
	for name, value := range cfg.Evidence.Trust.Keys {
		if !trustKeyName.MatchString(name) {
			return errors.New("evidence.trust.keys: invalid key name")
		}
		if _, err := parsePublicKey(value); err != nil {
			return fmt.Errorf("evidence.trust.keys.%s: %w", name, err)
		}
	}
	if id := cfg.Project.ID; id != "" && (len(id) > 128 || strings.TrimSpace(id) != id || strings.ContainsAny(id, "\x00\r\n")) {
		return errors.New("project.id must be a single line of at most 128 characters without surrounding spaces")
	}
	return nil
}

func (cfg configuration) matchMode() string {
	if cfg.Evidence.Trust.Match == matchPortable {
		return matchPortable
	}
	return matchStrict
}

func newProjectID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:]), nil
}

// GenerateSigningKey returns a new private key for evidence bundles and the public
// key to list under evidence.trust.keys.
func GenerateSigningKey() (private, public string, err error) {
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return "", "", err
	}
	return privateKeyPrefix + base64.StdEncoding.EncodeToString(key.Seed()),
		publicKeyPrefix + base64.StdEncoding.EncodeToString(pub), nil
}

func parsePublicKey(value string) (ed25519.PublicKey, error) {
	encoded, ok := strings.CutPrefix(strings.TrimSpace(value), publicKeyPrefix)
	data, err := base64.StdEncoding.DecodeString(encoded)
	if !ok || err != nil || len(data) != ed25519.PublicKeySize {
		return nil, errors.New("public keys must use ed25519:<base64 of 32 bytes>")
	}
	return ed25519.PublicKey(data), nil
}

func parsePrivateKey(value string) (ed25519.PrivateKey, error) {
	encoded, ok := strings.CutPrefix(strings.TrimSpace(value), privateKeyPrefix)
	data, err := base64.StdEncoding.DecodeString(encoded)
	if !ok || err != nil || len(data) != ed25519.SeedSize {
		return nil, errors.New("signing keys must use " + privateKeyPrefix + "<base64 of 32 bytes>; create one with vt evidence keygen")
	}
	return ed25519.NewKeyFromSeed(data), nil
}

func formatPublicKey(key ed25519.PublicKey) string {
	return publicKeyPrefix + base64.StdEncoding.EncodeToString(key)
}

type executionContext struct {
	Schema           string
	Revision         string
	Requirement      string
	Criterion        string
	Profile          string
	Selector         string
	MappingSources   []string
	CriterionContent string
	Command          []string
	ResultFormat     string
	TimeoutSeconds   int
	Image            string
	MinimumSeverity  string           `json:",omitempty"`
	MinimumScore     int              `json:",omitempty"`
	Strict           *strictExecution `json:",omitempty"`
}

type strictExecution struct {
	Platform       string
	ExecutableHash string
	DockerImage    string   `json:",omitempty"`
	DockerScript   string   `json:",omitempty"`
	DockerFlags    []string `json:",omitempty"`
}

// contextHashes fingerprint a plan without workspace paths, environment variables or
// database row IDs, so that another workspace can recognize the same check. The strict
// hash also binds the platform and the resolved executable or Docker image.
func (plan VerificationPlan) contextHashes(declared verificationProfile) (portable, strict string) {
	resultFormat := declared.ResultFormat
	if resultFormat == "" {
		resultFormat = "exit-code"
	}
	value := executionContext{
		Schema: "v1", Revision: plan.Revision, Requirement: plan.Requirement, Criterion: plan.Criterion,
		Profile: plan.Profile, Selector: plan.Selector, MappingSources: plan.MappingSources,
		CriterionContent: plan.CriterionContent, Command: declared.Command, ResultFormat: resultFormat,
		TimeoutSeconds: declared.TimeoutSeconds, Image: declared.Image, MinimumSeverity: plan.MinimumSeverity, MinimumScore: plan.MinimumScore,
	}
	portable = fingerprint(value)
	value.Strict = &strictExecution{Platform: plan.Platform, ExecutableHash: plan.ExecutableHash}
	if plan.Docker != nil {
		value.Strict.DockerImage, value.Strict.DockerScript, value.Strict.DockerFlags = plan.Docker.Image, plan.Docker.Bootstrap, plan.Docker.Flags
	}
	return portable, fingerprint(value)
}

// matchesPlan reports whether recorded evidence belongs to the given plan. Local evidence
// must match the full plan; imported evidence must match the context selected by the
// project's trust policy.
func (evidence HistoricalEvidence) matchesPlan(plan VerificationPlan, declared verificationProfile, mode string) bool {
	if evidence.ImportedFrom == "" {
		return evidence.planHash != "" && evidence.planHash == plan.Approval
	}
	portable, strict := plan.contextHashes(declared)
	if mode == matchPortable {
		return evidence.contextPortable != "" && evidence.contextPortable == portable
	}
	return evidence.contextStrict != "" && evidence.contextStrict == strict
}

// declaredProfile builds an unresolved profile for portable comparisons when the
// local workspace cannot resolve the executable itself.
func declaredProfile(cfg configuration, name string) (resolvedProfile, bool) {
	profile, ok := cfg.Profiles[name]
	if !ok || len(profile.Command) == 0 {
		return resolvedProfile{}, false
	}
	if profile.ResultFormat == "" {
		profile.ResultFormat = "exit-code"
	}
	return baseProfile(cfg, profile), true
}
