package localmcp

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"veritrellis/internal/project"
)

func fixtureStatus(revision string, count int) project.Status {
	data := project.Status{Revision: revision, RequirementCounts: map[string]int{}, CriterionCounts: map[string]int{}}
	for i := range count {
		state := "VERIFIED"
		if i%3 == 0 {
			state = "FAILED"
		}
		criterion := project.CriterionStatus{ID: "SC-001", Title: "Criterion", State: state, Checks: []project.CheckStatus{}}
		data.Requirements = append(data.Requirements, project.RequirementStatus{ID: fmt.Sprintf("REQ-%03d", i), Title: "Requirement", State: state, Criteria: []project.CriterionStatus{criterion}})
		data.RequirementCounts[state]++
		data.CriterionCounts[state]++
	}
	return data
}

func TestPageRequirementsReturnsEveryRequirementOnce(t *testing.T) {
	data := fixtureStatus("abc", 7)
	for _, state := range []string{"", "FAILED"} {
		seen := map[string]int{}
		cursor, pages := "", 0
		for {
			page, err := pageRequirements(data, state, 2, cursor, true)
			if err != nil {
				t.Fatal(err)
			}
			pages++
			for _, item := range page.Requirements {
				if item.Criteria != nil || (state != "" && item.State != state) {
					t.Fatalf("unexpected item: %+v", item)
				}
				seen[item.ID]++
			}
			if page.Revision != "abc" || page.Total == 0 {
				t.Fatalf("unexpected page metadata: %+v", page)
			}
			if cursor = page.NextCursor; cursor == "" {
				break
			}
		}
		want := 0
		for _, item := range data.Requirements {
			if state == "" || item.State == state {
				want++
				if seen[item.ID] != 1 {
					t.Fatalf("state %q: %s seen %d times", state, item.ID, seen[item.ID])
				}
			}
		}
		if len(seen) != want || pages != (want+1)/2 {
			t.Fatalf("state %q: %d of %d requirements in %d pages", state, len(seen), want, pages)
		}
	}
}

func TestPageRequirementsRejectsForeignCursors(t *testing.T) {
	data := fixtureStatus("abc", 5)
	first, err := pageRequirements(data, "", 2, "", false)
	if err != nil || first.NextCursor == "" || len(*first.Requirements[0].Criteria) != 1 || first.Total != 5 {
		t.Fatalf("unexpected first page: %+v, %v", first, err)
	}
	changed := fixtureStatus("abc", 5)
	changed.Requirements = changed.Requirements[1:]
	// Same length and same last ID before the cursor, but another requirement first.
	swapped := fixtureStatus("abc", 5)
	swapped.Requirements[0].ID = "REQ-999"
	for name, call := range map[string]func() error{
		"revision": func() error {
			_, err := pageRequirements(fixtureStatus("def", 5), "", 2, first.NextCursor, false)
			return err
		},
		"filter":  func() error { _, err := pageRequirements(data, "FAILED", 2, first.NextCursor, false); return err },
		"changed": func() error { _, err := pageRequirements(changed, "", 2, first.NextCursor, false); return err },
		"swapped": func() error { _, err := pageRequirements(swapped, "", 2, first.NextCursor, false); return err },
		"garbage": func() error { _, err := pageRequirements(data, "", 2, "not-a-cursor", false); return err },
		"limit":   func() error { _, err := pageRequirements(data, "", 201, "", false); return err },
	} {
		if err := call(); err == nil {
			t.Fatalf("%s: cursor accepted", name)
		} else if name == "revision" && !strings.Contains(err.Error(), "revision") {
			t.Fatalf("revision error lacks reason: %v", err)
		}
	}
	all, err := pageRequirements(data, "", 0, "", false)
	if err != nil || len(all.Requirements) != 5 || all.NextCursor != "" {
		t.Fatalf("default page should hold the whole fixture: %+v, %v", all, err)
	}
}

func TestStatusSummaryKeepsCounts(t *testing.T) {
	data := fixtureStatus("abc", 4)
	data.Requirements[1].Criteria = nil
	full, err := json.Marshal(statusView(data, false))
	if err != nil || strings.Count(string(full), `"criteria":`) != 4 {
		t.Fatalf("full status must keep every criteria key: %v\n%s", err, full)
	}
	summary := statusView(data, true)
	if !summary.Summary || len(summary.Requirements) != 4 || summary.RequirementCounts["FAILED"] != 2 || summary.CriterionCounts["VERIFIED"] != 2 {
		t.Fatalf("unexpected summary: %+v", summary)
	}
	for _, item := range summary.Requirements {
		if item.Criteria != nil || item.State == "" {
			t.Fatalf("summary item has details: %+v", item)
		}
	}
}
