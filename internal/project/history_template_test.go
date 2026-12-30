package project

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestHistoryTemplateEncoding(t *testing.T) {
	h := mixedHistory(t)
	checks := h.Processes["launch"].Checks
	template := groupTemplate{
		Members:      h.Scopes["scope"].Members,
		Requirements: h.Requirements,
		Criteria:     h.Criteria,
		Profiles:     h.Profiles,
		Mappings:     h.Mappings,
		Contexts:     h.Contexts,
		Selection:    h.Runs["run"].Selection,
		Checks:       checks,
		ContextIDs:   []string{"", h.Evidence["one"].ContextVersion},
	}
	// Include a selector larger than the initial capacity and characters
	// escaped by the original serializer. Every byte enters the manifest.
	large := template
	large.Checks = []historyCheck{{CaseID: strings.Repeat("<&>\u2028", 2048)}}
	for _, sample := range []groupTemplate{{}, template, large} {
		want, err := json.Marshal(sample)
		if err != nil {
			t.Fatal(err)
		}
		got, err := encodeGroupTemplate(sample)
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("changed template encoding (%d vs %d bytes): %v", len(got), len(want), err)
		}
	}
}

func TestHistoryOversizedTemplate(t *testing.T) {
	large := groupTemplate{Members: []string{strings.Repeat("x", historyMaxPayload)}}
	data, err := encodeGroupTemplate(large)
	if !errors.Is(err, errHistoryLimit) && (err != nil || len(data) <= historyMaxPayload) {
		t.Fatalf("expected fallback for large template: %d bytes, %v", len(data), err)
	}
}
