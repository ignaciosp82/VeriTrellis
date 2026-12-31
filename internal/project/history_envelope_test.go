package project

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestHistoryEnvelope(t *testing.T) {
	pub, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	other, _, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	digest := func(s string) string { return strings.Repeat(s, 64) }
	c := historyClaims{
		Schema: historyEnvelopeV1, Project: "project", Source: strings.Repeat("a", 40), Snapshot: digest("b"),
		Run: "run", Attempt: 1, Origin: "ci/workflow", Signer: "ci",
		Scope: digest("1"), Config: digest("2"), Mappings: digest("3"), Context: digest("4"),
		Results: digest("5"), Artifacts: []string{digest("7"), digest("6")},
	}
	policy := historySigners{"project": {"ci": pub, "alias": pub}, "other": {"ci": pub}}
	e, err := signHistory(c, key)
	if err != nil {
		t.Fatal(err)
	}
	// Pin the v1 field order, encoding and domain independently of the signer.
	if fmt.Sprintf("%x", sha256.Sum256(e.Manifest)) != "6283f19ec1822c5f36951b35c8b10a79b183f2799f5430e9c028bd0a0a4c8858" || !ed25519.Verify(pub, append([]byte("vt-history-envelope\x00"), e.Manifest...), e.Signature) {
		t.Fatal("v1 encoding changed")
	}
	wire, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	var decoded historyEnvelope
	if err := strictJSON(wire, &decoded); err != nil || decoded.verify(c, policy) != nil {
		t.Fatal("round trip failed", err)
	}
	if c.Artifacts[0] != digest("7") {
		t.Fatal("modified caller")
	}
	changed := func() historyClaims { v := c; v.Artifacts = slices.Clone(c.Artifacts); return v }
	reordered := changed()
	slices.Reverse(reordered.Artifacts)
	if e.verify(reordered, policy) != nil {
		t.Fatal("artifact order changed identity")
	}
	for name, edit := range map[string]func(*historyClaims){
		"project":       func(v *historyClaims) { v.Project = "other" },
		"source":        func(v *historyClaims) { v.Source = digest("f") },
		"snapshot":      func(v *historyClaims) { v.Snapshot = digest("f") },
		"run":           func(v *historyClaims) { v.Run = "other" },
		"attempt":       func(v *historyClaims) { v.Attempt++ },
		"origin":        func(v *historyClaims) { v.Origin = "ci/other" },
		"signer":        func(v *historyClaims) { v.Signer = "alias" },
		"scope":         func(v *historyClaims) { v.Scope = digest("f") },
		"configuration": func(v *historyClaims) { v.Config = digest("f") },
		"mappings":      func(v *historyClaims) { v.Mappings = digest("f") },
		"context":       func(v *historyClaims) { v.Context = digest("f") },
		"results":       func(v *historyClaims) { v.Results = digest("f") },
		"artifact":      func(v *historyClaims) { v.Artifacts[0] = digest("f") },
		"omission":      func(v *historyClaims) { v.Artifacts = nil },
	} {
		t.Run(name, func(t *testing.T) {
			v := changed()
			edit(&v)
			different, err := signHistory(v, key)
			if err != nil {
				t.Fatal(err)
			}
			if different.verify(c, policy) == nil || e.verify(v, policy) == nil {
				t.Fatal("accepted different signed claims")
			}
			different.Signature = e.Signature
			if different.verify(v, policy) == nil {
				t.Fatal("accepted altered manifest")
			}
		})
	}
	for _, p := range []historySigners{nil, {"other": {"ci": pub}}, {"project": {"other": pub}}, {"project": {"ci": other}}, {"project": {"ci": {1}}}} {
		if e.verify(c, p) == nil {
			t.Fatal("accepted untrusted signer")
		}
	}
	for _, sig := range [][]byte{nil, e.Signature[:63], ed25519.Sign(key, e.Manifest)} {
		if (historyEnvelope{e.Manifest, sig}).verify(c, policy) == nil {
			t.Fatal("accepted invalid signature")
		}
	}
	if (historyEnvelope{append(bytes.Clone(e.Manifest), ' '), e.Signature}).verify(c, policy) == nil {
		t.Fatal("accepted noncanonical bytes")
	}
	for _, edit := range []func(*historyClaims){
		func(v *historyClaims) { v.Schema = "veritrellis.history/v2" },
		func(v *historyClaims) { v.Attempt = 0 },
		func(v *historyClaims) { v.Run = "\xff" },
		func(v *historyClaims) { v.Origin = " " },
		func(v *historyClaims) { v.Project = "" },
		func(v *historyClaims) { v.Source = "HEAD" },
		func(v *historyClaims) { v.Snapshot = "abc" },
		func(v *historyClaims) { v.Scope = "" },
		func(v *historyClaims) { v.Artifacts[1] = v.Artifacts[0] },
		func(v *historyClaims) { v.Artifacts[1] = "invalid" },
	} {
		v := changed()
		edit(&v)
		if _, err := signHistory(v, key); err == nil {
			t.Fatal("signed invalid claims")
		}
		slices.Sort(v.Artifacts)
		data, _ := json.Marshal(v)
		if (historyEnvelope{data, ed25519.Sign(key, historySigningInput(data))}).verify(v, policy) == nil {
			t.Fatal("accepted signed invalid claims")
		}
	}
	if _, err := signHistory(c, nil); err == nil {
		t.Fatal("accepted missing key")
	}
}
