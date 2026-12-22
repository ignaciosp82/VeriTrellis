package project

import (
	"slices"
	"testing"
)

// TestSuggestionRanking checks the words, scores and order of the local provider.
func TestSuggestionRanking(t *testing.T) {
	for text, want := range map[string][]string{
		"expiredToken HTTPServer_v2 is-rejected": {"expir", "reject", "server", "token"},
		"El pedido cancelado se reembolsó":       {"cancelado", "pedido", "reembolsó"},
		"stopped stopping stops":                 {"stop"},
	} {
		found := words(text)
		var got []string
		for word := range found {
			if word != "http" {
				got = append(got, word)
			}
		}
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Errorf("words(%q) = %q, want %q", text, got, want)
		}
	}
	for text, want := range map[string]bool{
		"// Covers SC-042-01.": true, "SC-042-01": true, "SC-042-011": false, "XSC-042-01": false, "SC-042-01-02": false, "A-SC-042-01": false, "none, then SC-042-01x SC-042-01": true,
	} {
		if mentions(text, "SC-042-01") != want {
			t.Errorf("mentions(%q) != %v", text, want)
		}
	}
	index := indexTests([]localTest{
		{Selector: "app::TestLogin", label: "app::TestLogin", body: "rejects an expired token"},
		{Selector: "app::TestExpiredToken", label: "app::TestExpiredToken", body: "rejected"},
		{Selector: "app::TestB", label: "app::TestB", body: "// SC-042-01"},
		{Selector: "app::TestA", label: "app::TestA", body: "// SC-042-01"},
		{Selector: "app::TestExpiredCoupon", label: "app::TestExpiredCoupon"},
	})
	ranked := index.rank(RequirementDetails{Title: "Sessions"}, CriterionDetails{ID: "SC-042-01", Title: "Expired token is rejected"})
	var order []string
	for _, item := range ranked {
		order = append(order, item.Selector)
	}
	if !slices.Equal(order, []string{"app::TestA", "app::TestB", "app::TestExpiredToken"}) || ranked[0].Score != 100 || ranked[2].Score >= 100 ||
		ranked[2].Rationale != "name shares token, expired; source shares rejected" {
		t.Fatalf("unexpected ranking: %+v", ranked)
	}
	if empty := index.rank(RequirementDetails{}, CriterionDetails{ID: "SC-1"}); len(empty) != 0 {
		t.Fatalf("a criterion without words has suggestions: %+v", empty)
	}
}
