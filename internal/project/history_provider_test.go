package project

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"sync"
	"testing"
)

// JSON provides test isolation only. Real stores can load normalized rows.
type memoryHistory struct {
	mu      sync.Mutex
	records map[historyKey][]byte
	caps    historyCapabilities
	calls   int
	fail    bool
}

func (m *memoryHistory) capabilities() historyCapabilities { return m.caps }
func (m *memoryHistory) readRun(ctx context.Context, key historyKey) (historyModel, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var h historyModel
	if err := ctx.Err(); err != nil {
		return h, err
	}
	data, ok := m.records[key]
	if !ok {
		return h, errors.New("missing run")
	}
	err := json.Unmarshal(data, &h)
	return h, err
}

func (m *memoryHistory) publishRun(ctx context.Context, key historyKey, h historyModel) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.calls++
	data, err := json.Marshal(h)
	if err != nil {
		return err
	}
	if prev, ok := m.records[key]; ok {
		var old historyModel
		if err := json.Unmarshal(prev, &old); err != nil {
			return err
		}
		for id, s := range old.Scopes {
			other, ok := h.Scopes[id]
			if !ok || s.Revision != other.Revision {
				return errors.New("conflicting scope")
			}
			a, b := slices.Clone(s.Members), slices.Clone(other.Members)
			slices.Sort(a)
			slices.Sort(b)
			if !slices.Equal(a, b) {
				return errors.New("conflicting membership")
			}
			old.Scopes[id] = other
		}
		if err := old.admitRun(historyInvocation{key.Project, key.Run, h.Runs[key.Run]}); err != nil {
			return err
		}
		old.Runs[key.Run] = h.Runs[key.Run]
		if !reflect.DeepEqual(old, h) {
			return errors.New("conflicting facts")
		}
		return nil
	}
	if m.fail {
		return errors.New("injected commit failure")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	m.records[key] = data
	return nil
}

type readView struct{ historyReader }

func TestHistoryProvider(t *testing.T) {
	const base = snapshotReads | atomicPublication | projectIsolation
	makeStore := func() *memoryHistory { return &memoryHistory{records: make(map[historyKey][]byte), caps: base} }
	t.Run("contract", func(t *testing.T) { historyContract(t, makeStore()) })
	ctx := t.Context()
	h := mixedHistory(t)
	key := historyKey{"project", "run"}
	m := makeStore()
	for _, missing := range []historyCapabilities{snapshotReads, atomicPublication, projectIsolation, authorizedWrites, signedManifests, authenticatedTransport, rollbackDetection, 1 << 31} {
		m.caps = base &^ missing
		if publishHistory(ctx, m, key, h, missing&^base) == nil || m.calls != 0 {
			t.Fatal("writer called without guarantees")
		}
	}
	m.caps = base
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if publishHistory(canceled, m, key, h, 0) == nil || publishHistory(ctx, readView{m}, key, h, 0) == nil || m.calls != 0 {
		t.Fatal("read-only or canceled write")
	}
	m.fail = true
	if publishHistory(ctx, m, key, h, 0) == nil || m.calls != 1 || len(m.records) != 0 {
		t.Fatal("failed commit visible")
	}
	m.fail = false
	delete(h.Contexts, h.Evidence["one"].ContextVersion)
	if publishHistory(ctx, m, key, h, 0) == nil || m.calls != 1 {
		t.Fatal("invalid snapshot reached writer")
	}
}

// Run against a fresh instance of each writable provider.
func historyContract(t *testing.T, p historyPublisher) {
	t.Helper()
	ctx := t.Context()
	h := mixedHistory(t)
	key := historyKey{"project", "run"}
	if err := publishHistory(ctx, p, key, h, 0); err != nil {
		t.Fatal(err)
	}
	slices.Reverse(h.Scopes["scope"].Members)
	if err := publishHistory(ctx, p, key, h, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := queryHistory(ctx, p, historyKey{"other", "run"}, 0); err == nil {
		t.Fatal("cross-project read")
	}
	if err := publishHistory(ctx, p, historyKey{"other", "run"}, h, 0); err == nil {
		t.Fatal("cross-project publication")
	}
	delete(h.Reviews, "review")
	if publishHistory(ctx, p, key, h, 0) == nil {
		t.Fatal("accepted conflicting replay")
	}
	reader := readView{p}
	got, err := queryHistory(ctx, reader, key, 0)
	if err != nil || len(got.Reviews) != 1 || len(got.Evidence) != 3 {
		t.Fatalf("damaged snapshot: %v", err)
	}
	delete(got.Evidence, "one")
	again, err := queryHistory(ctx, reader, key, 0)
	if err != nil || len(again.Evidence) != 3 {
		t.Fatal("mutable read leaked into store")
	}
}

func TestHistoryConcurrentReplay(t *testing.T) {
	store := &memoryHistory{records: make(map[historyKey][]byte), caps: snapshotReads | atomicPublication | projectIsolation}
	key := historyKey{"project", "run"}
	h := mixedHistory(t)
	ctx := t.Context()
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if err := publishHistory(ctx, store, key, h, 0); err != nil {
				t.Error(err)
				return
			}
			got, err := queryHistory(ctx, store, key, 0)
			if err != nil || len(got.Results) != 2 {
				t.Errorf("incomplete read: %v", err)
			}
		})
	}
	wg.Wait()
	if len(store.records) != 1 {
		t.Fatal("duplicate records")
	}
}

func TestHistoryInvalidText(t *testing.T) {
	bad := string([]byte{0xff})
	for _, field := range []string{"revision", "reviewer", "decision", "review ID"} {
		h := mixedHistory(t)
		s, r := h.Scopes["scope"], h.Reviews["review"]
		switch field {
		case "revision":
			s.Revision = bad
		case "reviewer":
			r.Reviewer = bad
		case "decision":
			r.Decision = bad
		}
		h.Scopes["scope"], h.Reviews["review"] = s, r
		if field == "review ID" {
			delete(h.Reviews, "review")
			h.Reviews[bad] = r
		}
		m := &memoryHistory{caps: snapshotReads | atomicPublication | projectIsolation, records: make(map[historyKey][]byte)}
		if publishHistory(t.Context(), m, historyKey{"project", "run"}, h, 0) == nil || m.calls != 0 {
			t.Errorf("invalid %s reached writer", field)
		}
	}
}
