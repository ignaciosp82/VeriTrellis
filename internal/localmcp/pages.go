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
	defaultPageSize = 50
	maxPageSize     = 200
	maxCursorBytes  = 1024
)

// requirementView is a requirement as returned by MCP queries. Summary mode
// leaves out criteria, files and tasks, which get_requirement_details returns.
type requirementView struct {
	ID       string                     `json:"id"`
	Title    string                     `json:"title"`
	State    string                     `json:"state"`
	Criteria *[]project.CriterionStatus `json:"criteria,omitempty"`
	Files    []string                   `json:"files,omitempty"`
	Tasks    []project.TaskLink         `json:"tasks,omitempty"`
}

type statusResult struct {
	queryContext
	Summary           bool              `json:"summary,omitempty"`
	Requirements      []requirementView `json:"requirements"`
	RequirementCounts map[string]int    `json:"requirement_counts"`
	CriterionCounts   map[string]int    `json:"criterion_counts"`
}

type requirementList struct {
	queryContext
	Summary      bool              `json:"summary,omitempty"`
	Total        int               `json:"total"`
	Requirements []requirementView `json:"requirements"`
	NextCursor   string            `json:"next_cursor,omitempty"`
}

// pageCursor is the decoded form of an opaque cursor. It binds a page to the
// revision and filter that produced it and to the requirements already
// returned, so a client cannot silently mix pages from different project states.
type pageCursor struct {
	Version  int    `json:"v"`
	Revision string `json:"r"`
	State    string `json:"s,omitempty"`
	Offset   int    `json:"o"`
	Seen     string `json:"h"`
	// Snapshot names the evaluated status that later pages may reuse while its inputs
	// are unchanged. Cursors without it are still accepted.
	Snapshot string `json:"k,omitempty"`
}

func view(item project.RequirementStatus, summary bool) requirementView {
	if summary {
		return requirementView{ID: item.ID, Title: item.Title, State: item.State}
	}
	// A pointer keeps the criteria key in full mode, as the CLI writes it,
	// even for a requirement without criteria.
	return requirementView{item.ID, item.Title, item.State, &item.Criteria, item.Files, item.Tasks}
}

func statusView(data project.Status, summary bool) statusResult {
	result := statusResult{queryInfo(data), summary, make([]requirementView, 0, len(data.Requirements)), data.RequirementCounts, data.CriterionCounts}
	for _, item := range data.Requirements {
		result.Requirements = append(result.Requirements, view(item, summary))
	}
	return result
}

func encodeCursor(cursor pageCursor) string {
	data, _ := json.Marshal(cursor)
	return base64.RawURLEncoding.EncodeToString(data)
}

func decodeCursor(text string) (pageCursor, error) {
	var cursor pageCursor
	if len(text) > maxCursorBytes {
		return cursor, errors.New("invalid cursor")
	}
	data, err := base64.RawURLEncoding.DecodeString(text)
	if err != nil || json.Unmarshal(data, &cursor) != nil || cursor.Version != 1 || cursor.Offset < 1 || cursor.Seen == "" {
		return cursor, errors.New("invalid cursor; request the first page without a cursor")
	}
	return cursor, nil
}

// pageRequirements filters requirements by state in their stable status order
// (source, line, ID) and returns one page with a cursor for the next one.
func pageRequirements(data project.Status, state string, limit int, cursorText string, summary bool) (requirementList, error) {
	return pageSnapshot(data, "", state, limit, cursorText, summary)
}

// pageSnapshot pages a status that the server keeps as snapshot, which the next
// cursor names. An empty snapshot means the status was not kept.
func pageSnapshot(data project.Status, snapshot, state string, limit int, cursorText string, summary bool) (requirementList, error) {
	if limit < 0 || limit > maxPageSize {
		return requirementList{}, fmt.Errorf("limit must be between 1 and %d", maxPageSize)
	}
	if limit == 0 {
		limit = defaultPageSize
	}
	var matching []project.RequirementStatus
	for _, item := range data.Requirements {
		if state == "" || item.State == state {
			matching = append(matching, item)
		}
	}
	start := 0
	if cursorText != "" {
		cursor, err := decodeCursor(cursorText)
		if err != nil {
			return requirementList{}, err
		}
		if cursor.Revision != data.Revision {
			return requirementList{}, fmt.Errorf("cursor belongs to revision %q, but the project is at %q; request the first page without a cursor", cursor.Revision, data.Revision)
		}
		if cursor.State != state {
			return requirementList{}, fmt.Errorf("cursor was issued for state filter %q, not %q", cursor.State, state)
		}
		if cursor.Offset > len(matching) || seenHash(matching[:cursor.Offset]) != cursor.Seen {
			return requirementList{}, errors.New("requirements changed since the cursor was issued; request the first page without a cursor")
		}
		start = cursor.Offset
	}
	end := min(start+limit, len(matching))
	result := requirementList{queryInfo(data), summary, len(matching), make([]requirementView, 0, end-start), ""}
	for _, item := range matching[start:end] {
		result.Requirements = append(result.Requirements, view(item, summary))
	}
	if end < len(matching) {
		result.NextCursor = encodeCursor(pageCursor{1, data.Revision, state, end, seenHash(matching[:end]), snapshot})
	}
	return result, nil
}

// seenHash fingerprints the IDs already returned, so a cursor is rejected when
// any requirement before it joined, left or moved in the filtered list.
func seenHash(items []project.RequirementStatus) string {
	hash := sha256.New()
	for _, item := range items {
		hash.Write([]byte(item.ID))
		hash.Write([]byte{0})
	}
	return base64.RawURLEncoding.EncodeToString(hash.Sum(nil)[:16])
}
