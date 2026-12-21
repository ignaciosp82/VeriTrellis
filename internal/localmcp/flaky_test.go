package localmcp

import (
	"fmt"
	"reflect"
	"testing"

	"veritrellis/internal/project"
)

func flakyFixture(count int) project.TestQuality {
	quality := project.TestQuality{MinimumAttempts: 5, Counts: map[string]int{project.QualityFlaky: count}, Checks: []project.QualityCheck{}}
	for i := range count {
		check := project.QualityCheck{Status: project.QualityFlaky, Requirement: "REQ-1", Criterion: fmt.Sprintf("AC-%d", i),
			Profile: "unit", Selector: "test", Revision: "abc", Context: "ctx", Attempts: 60, Passed: 30, Failed: 30}
		for id := range 60 {
			check.Evidence = append(check.Evidence, project.QualityAttempt{ID: int64(i*100 + id), Result: "PASSED"})
		}
		quality.Checks = append(quality.Checks, check)
	}
	return quality
}

// TestFlakyChecksPages reads every listed check once, with all its evidence, and
// rejects limits out of range and cursors issued before the checks changed.
func TestFlakyChecksPages(t *testing.T) {
	quality := flakyFixture(7)
	var checks []project.QualityCheck
	cursor, pages := "", 0
	for {
		page, err := pageFlaky(quality, 3, cursor)
		if err != nil {
			t.Fatal(err)
		}
		pages++
		if page.Total != 7 || !reflect.DeepEqual(page.Counts, quality.Counts) || page.MinimumAttempts != 5 {
			t.Fatalf("page metadata: %+v", page)
		}
		checks = append(checks, page.Checks...)
		if cursor = page.NextCursor; cursor == "" {
			break
		}
	}
	if pages != 3 || !reflect.DeepEqual(checks, quality.Checks) {
		t.Fatalf("%d pages returned %d checks", pages, len(checks))
	}
	whole, err := pageFlaky(quality, 0, "")
	if err != nil || whole.NextCursor != "" || !reflect.DeepEqual(whole.TestQuality, quality) {
		t.Fatalf("the default page must equal the CLI result: %v", err)
	}

	first, _ := pageFlaky(quality, 3, "")
	changed := flakyFixture(7)
	changed.Checks[1].Attempts++
	for name, call := range map[string]func() error{
		"changed": func() error { _, err := pageFlaky(changed, 3, first.NextCursor); return err },
		"shorter": func() error { _, err := pageFlaky(flakyFixture(2), 3, first.NextCursor); return err },
		"garbage": func() error { _, err := pageFlaky(quality, 3, "not-a-cursor"); return err },
		"limit":   func() error { _, err := pageFlaky(quality, maxFlakyChecks+1, ""); return err },
	} {
		if call() == nil {
			t.Fatalf("%s: accepted", name)
		}
	}
}
