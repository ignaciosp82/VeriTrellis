package localmcp

import (
	"context"
	"testing"
	"time"

	"veritrellis/internal/project"
)

// pagingFixture serves a status that the test can change between pages, and counts
// how often the server evaluated it.
type pagingFixture struct {
	status      project.Status
	token       string
	evaluations int
}

func (f *pagingFixture) pages() *statusPages {
	return newStatusPages(
		func(context.Context) (project.Status, error) { f.evaluations++; return f.status, nil },
		func(context.Context) (string, error) { return f.token, nil })
}

// walk reads every page of a listing and returns the IDs in order.
func walk(t *testing.T, pages *statusPages, state string, limit int, between func(page int)) []string {
	t.Helper()
	var ids []string
	cursor := ""
	for page := 0; ; page++ {
		result, err := pages.list(context.Background(), listInput{State: state, Limit: limit, Cursor: cursor, Summary: true})
		if err != nil {
			t.Fatal(err)
		}
		for _, item := range result.Requirements {
			ids = append(ids, item.ID)
		}
		if cursor = result.NextCursor; cursor == "" {
			return ids
		}
		if between != nil {
			between(page)
		}
	}
}

func TestStatusPagesEvaluateOncePerSnapshot(t *testing.T) {
	fixture := &pagingFixture{status: fixtureStatus("abc", 100), token: "t1"}
	pages := fixture.pages()
	for _, state := range []string{"", "FAILED"} {
		fixture.evaluations = 0
		ids := walk(t, pages, state, 7, nil)
		want := 0
		for _, item := range fixture.status.Requirements {
			if state == "" || item.State == state {
				if ids[want] != item.ID {
					t.Fatalf("state %q: page order differs at %d: %s", state, want, ids[want])
				}
				want++
			}
		}
		if len(ids) != want || fixture.evaluations != 1 {
			t.Fatalf("state %q: %d of %d requirements with %d evaluations", state, len(ids), want, fixture.evaluations)
		}
	}
}

func TestStatusPagesReevaluateChangedInputs(t *testing.T) {
	// New evidence on the same commit changes the token. Later pages see the new
	// state, and a filtered listing whose earlier pages changed is rejected as before.
	fixture := &pagingFixture{status: fixtureStatus("abc", 20), token: "t1"}
	pages := fixture.pages()
	ids := walk(t, pages, "", 5, func(page int) {
		if page == 1 {
			fixture.status = fixtureStatus("abc", 20)
			fixture.status.Requirements[16].State = "FAILED"
			fixture.token = "t2"
		}
	})
	if len(ids) != 20 || fixture.evaluations != 2 {
		t.Fatalf("%d requirements with %d evaluations", len(ids), fixture.evaluations)
	}
	last, err := pages.list(context.Background(), listInput{State: "FAILED", Limit: 50})
	if err != nil || len(last.Requirements) != 8 {
		t.Fatalf("the new evidence is not visible: %+v, %v", last, err)
	}

	fixture.token = "t3"
	first, err := pages.list(context.Background(), listInput{State: "FAILED", Limit: 2})
	if err != nil || first.NextCursor == "" {
		t.Fatalf("first page: %+v, %v", first, err)
	}
	fixture.status.Requirements[0].State = "VERIFIED"
	fixture.token = "t4"
	if _, err := pages.list(context.Background(), listInput{State: "FAILED", Limit: 2, Cursor: first.NextCursor}); err == nil {
		t.Fatal("a cursor over changed earlier pages was accepted")
	}

	// A new commit changes the revision: the cursor is rejected as before.
	fixture.token = "t5"
	first, _ = pages.list(context.Background(), listInput{Limit: 2})
	fixture.status = fixtureStatus("def", 20)
	fixture.token = "t6"
	if _, err := pages.list(context.Background(), listInput{Limit: 2, Cursor: first.NextCursor}); err == nil {
		t.Fatal("a cursor from another revision was accepted")
	}
}

func TestStatusPagesWithoutToken(t *testing.T) {
	// A dirty worktree has no token: every page is evaluated, as before.
	fixture := &pagingFixture{status: fixtureStatus("abc", 10), token: ""}
	pages := fixture.pages()
	if ids := walk(t, pages, "", 3, nil); len(ids) != 10 || fixture.evaluations != 4 {
		t.Fatalf("%d requirements with %d evaluations", len(ids), fixture.evaluations)
	}
	if len(pages.snapshots) != 0 {
		t.Fatal("a status without a token was kept")
	}
}

func TestStatusPagesBoundSnapshots(t *testing.T) {
	fixture := &pagingFixture{status: fixtureStatus("abc", 10), token: "t1"}
	pages := fixture.pages()
	clock := time.Unix(0, 0)
	pages.now = func() time.Time { return clock }
	var cursors []string
	for range maxSnapshots + 2 {
		first, err := pages.list(context.Background(), listInput{Limit: 3})
		if err != nil {
			t.Fatal(err)
		}
		cursors = append(cursors, first.NextCursor)
		clock = clock.Add(time.Second)
	}
	if len(pages.snapshots) != maxSnapshots {
		t.Fatalf("%d snapshots kept", len(pages.snapshots))
	}
	// An evicted snapshot falls back to a fresh evaluation and still pages correctly.
	fixture.evaluations = 0
	if page, err := pages.list(context.Background(), listInput{Limit: 3, Cursor: cursors[0]}); err != nil || len(page.Requirements) != 3 || fixture.evaluations != 1 {
		t.Fatalf("evicted snapshot: %+v, %v, %d evaluations", page, err, fixture.evaluations)
	}
	fixture.evaluations = 0
	if _, err := pages.list(context.Background(), listInput{Limit: 3, Cursor: cursors[len(cursors)-1]}); err != nil || fixture.evaluations != 0 {
		t.Fatalf("kept snapshot was evaluated again: %v, %d", err, fixture.evaluations)
	}
	clock = clock.Add(snapshotTTL + time.Second)
	if _, err := pages.list(context.Background(), listInput{Limit: 3, Cursor: cursors[len(cursors)-1]}); err != nil || fixture.evaluations != 1 {
		t.Fatalf("expired snapshot was reused: %v, %d", err, fixture.evaluations)
	}
}
