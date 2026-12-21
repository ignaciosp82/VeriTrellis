package localmcp

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"

	"veritrellis/internal/project"
)

const (
	maxSnapshots = 4
	snapshotTTL  = 15 * time.Minute
)

// statusPages serves list_requirements pages. The first page evaluates status and
// keeps it as a snapshot together with a token of its inputs. A later page reuses the
// snapshot named in its cursor only while the token is unchanged, so paging through
// N requirements evaluates the project once instead of N/limit times. Any new
// evidence, import, configuration, mapping, executable or commit changes the token,
// and the page is evaluated afresh as before, with the same cursor checks.
type statusPages struct {
	evaluate func(context.Context) (project.Status, error)
	token    func(context.Context) (string, error)
	now      func() time.Time

	mu        sync.Mutex
	snapshots map[string]statusSnapshot
}

type statusSnapshot struct {
	token   string
	status  project.Status
	created time.Time
}

func newStatusPages(evaluate func(context.Context) (project.Status, error), token func(context.Context) (string, error)) *statusPages {
	return &statusPages{evaluate: evaluate, token: token, now: time.Now, snapshots: map[string]statusSnapshot{}}
}

func (pages *statusPages) list(ctx context.Context, in listInput) (requirementList, error) {
	// The token is taken before evaluation: anything that changes afterwards changes
	// the next token too, so a snapshot is never newer than its token.
	token, err := pages.token(ctx)
	if err != nil {
		token = ""
	}
	if token != "" && in.Cursor != "" {
		if cursor, err := decodeCursor(in.Cursor); err == nil && cursor.Snapshot != "" {
			if data, ok := pages.reuse(cursor.Snapshot, token); ok {
				return pageSnapshot(data, cursor.Snapshot, in.State, in.Limit, in.Cursor, in.Summary)
			}
		}
	}
	data, err := pages.evaluate(ctx)
	if err != nil {
		return requirementList{}, err
	}
	return pageSnapshot(data, pages.keep(token, data), in.State, in.Limit, in.Cursor, in.Summary)
}

func (pages *statusPages) reuse(id, token string) (project.Status, bool) {
	pages.mu.Lock()
	defer pages.mu.Unlock()
	snapshot, ok := pages.snapshots[id]
	if !ok || snapshot.token != token || pages.now().Sub(snapshot.created) > snapshotTTL {
		return project.Status{}, false
	}
	return snapshot.status, true
}

func (pages *statusPages) keep(token string, data project.Status) string {
	if token == "" {
		return ""
	}
	pages.mu.Lock()
	defer pages.mu.Unlock()
	now := pages.now()
	for id, snapshot := range pages.snapshots {
		if now.Sub(snapshot.created) > snapshotTTL {
			delete(pages.snapshots, id)
		}
	}
	for len(pages.snapshots) >= maxSnapshots {
		oldest := ""
		for id, snapshot := range pages.snapshots {
			if oldest == "" || snapshot.created.Before(pages.snapshots[oldest].created) {
				oldest = id
			}
		}
		delete(pages.snapshots, oldest)
	}
	random := make([]byte, 12)
	rand.Read(random)
	id := hex.EncodeToString(random)
	pages.snapshots[id] = statusSnapshot{token, data, now}
	return id
}
