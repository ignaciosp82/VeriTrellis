package localmcp

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"

	"veritrellis/internal/project"
)

const (
	defaultFlakyChecks = 100
	maxFlakyChecks     = 500
)

type flakyInput struct {
	Limit  int    `json:"limit,omitempty" jsonschema:"Listed checks per page, from 1 to 500. Defaults to 100"`
	Cursor string `json:"cursor,omitempty" jsonschema:"next_cursor from the previous page"`
}

// flakyResult is vt history --flaky --format json with one page of the listed checks.
// Every listed check keeps all of its evidence IDs; total and next_cursor say whether
// more checks follow, so nothing is dropped silently.
type flakyResult struct {
	project.TestQuality
	Total      int    `json:"total"`
	NextCursor string `json:"next_cursor,omitempty"`
}

type flakyCursor struct {
	Version int    `json:"v"`
	Offset  int    `json:"o"`
	Seen    string `json:"h"`
}

func pageFlaky(quality project.TestQuality, limit int, cursorText string) (flakyResult, error) {
	if limit < 0 || limit > maxFlakyChecks {
		return flakyResult{}, fmt.Errorf("limit must be between 1 and %d", maxFlakyChecks)
	}
	if limit == 0 {
		limit = defaultFlakyChecks
	}
	checks := quality.Checks
	start := 0
	if cursorText != "" {
		var cursor flakyCursor
		data, err := base64.RawURLEncoding.DecodeString(cursorText)
		if len(cursorText) > maxCursorBytes || err != nil || json.Unmarshal(data, &cursor) != nil || cursor.Version != 1 || cursor.Offset < 1 {
			return flakyResult{}, errors.New("invalid cursor; request the first page without a cursor")
		}
		if cursor.Offset > len(checks) || seenChecks(checks[:cursor.Offset]) != cursor.Seen {
			return flakyResult{}, errors.New("flaky checks changed since the cursor was issued; request the first page without a cursor")
		}
		start = cursor.Offset
	}
	end := min(start+limit, len(checks))
	result := flakyResult{TestQuality: quality, Total: len(checks)}
	result.Checks = checks[start:end]
	if end < len(checks) {
		data, _ := json.Marshal(flakyCursor{1, end, seenChecks(checks[:end])})
		result.NextCursor = base64.RawURLEncoding.EncodeToString(data)
	}
	return result, nil
}

// seenChecks fingerprints the checks already returned with their status and attempt
// counts, so new evidence that reorders or changes them invalidates the cursor.
func seenChecks(checks []project.QualityCheck) string {
	hash := sha256.New()
	for _, check := range checks {
		fmt.Fprintf(hash, "%s\x00%s\x00%s\x00%s\x00%s\x00%s\x00%s\x00%d\x00", check.Status, check.Requirement, check.Criterion,
			check.Profile, check.Selector, check.Revision, check.Context, check.Attempts)
	}
	return base64.RawURLEncoding.EncodeToString(hash.Sum(nil)[:16])
}
