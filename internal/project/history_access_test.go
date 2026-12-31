package project

import (
	"context"
	"errors"
	"sync"
	"testing"
)

const sharedCaps = snapshotReads | projectIsolation | authenticatedTransport | authorizedReads | atomicPublication | authorizedWrites

// The provider owns both the grant and the lock protecting policy changes.
type sharedHistory struct {
	mu    sync.Mutex
	grant historyGrant
	store memoryHistory
}

func (p *sharedHistory) capabilities() historyCapabilities { return p.store.caps }
func (p *sharedHistory) readRun(ctx context.Context, k historyKey) (historyModel, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.grant.authorize(ctx, p, k.Project, readSharedHistory); err != nil {
		return historyModel{}, err
	}
	return p.store.readRun(ctx, k)
}
func (p *sharedHistory) publishRun(ctx context.Context, k historyKey, h historyModel) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.grant.authorizePublication(ctx, p, k, h); err != nil {
		return err
	}
	return p.store.publishRun(ctx, k, h)
}

func TestHistoryRoles(t *testing.T) {
	p := &memoryHistory{caps: sharedCaps}
	for roles := historyRoles(0); roles <= allHistoryRoles; roles++ {
		g := historyGrant{project: "p", roles: roles}
		for action, want := range map[historyAction]historyRoles{readSharedHistory: roleReader, appendAutomated: rolePublisher, appendReviews: roleReviewer, rebuildIndexes: roleMaintainer, compactStore: roleMaintainer, backupStore: roleMaintainer, manageAccess: roleAdmin, applyRetention: roleAdmin, recoverStore: roleAdmin, 0: 0, 255: 0} {
			for _, project := range []string{"p", "other", ""} {
				for _, agent := range []bool{false, true} {
					for _, approved := range []bool{false, true} {
						g.agent, g.agentWritesApproved = agent, approved
						allowed := roles&want != 0 && project == "p" && (!agent || approved || action == readSharedHistory)
						if (g.authorize(t.Context(), p, project, action) == nil) != allowed {
							t.Fatalf("grant %+v action %d project %q", g, action, project)
						}
					}
				}
			}
		}
	}
	if (historyGrant{project: "p", roles: 255}).authorize(t.Context(), p, "p", readSharedHistory) == nil {
		t.Fatal("unknown role accepted")
	}
}

func TestHistoryProviderAuthorization(t *testing.T) {
	ctx := t.Context()
	k := historyKey{"project", "run"}
	h := mixedHistory(t)
	p := &sharedHistory{store: memoryHistory{caps: sharedCaps, records: make(map[historyKey][]byte)}, grant: historyGrant{project: k.Project, roles: rolePublisher | roleReviewer}}
	if err := publishHistory(ctx, p, k, h, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := queryHistory(ctx, p, k, 0); !errors.Is(err, errHistoryDenied) {
		t.Fatal("implicit read")
	}
	p.grant.roles = roleReader
	if _, err := queryHistory(ctx, p, k, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := p.readRun(ctx, historyKey{"other", "run"}); !errors.Is(err, errHistoryDenied) {
		t.Fatal("cross-project lookup")
	}
	for _, role := range []historyRoles{roleReader, rolePublisher, roleReviewer, roleAdmin, roleMaintainer} {
		p.grant.roles = role
		if !errors.Is(p.publishRun(ctx, k, h), errHistoryDenied) || p.store.calls != 1 {
			t.Fatal("revoked replay reached storage", role)
		}
	}
	auto := mixedHistory(t)
	auto.Reviews = nil
	p.grant.roles = rolePublisher
	if err := p.grant.authorizePublication(ctx, p, k, auto); err != nil {
		t.Fatal(err)
	}
	manual := mixedHistory(t)
	manual.Processes = nil
	manual.Results = nil
	manual.Evidence = nil
	p.grant.roles = roleReviewer
	if p.grant.authorizePublication(ctx, p, k, manual) == nil {
		t.Fatal("selection bypassed publisher")
	}
	run := manual.Runs[k.Run]
	run.Selection = nil
	manual.Runs[k.Run] = run
	if err := p.grant.authorizePublication(ctx, p, k, manual); err != nil {
		t.Fatal(err)
	}
	p.grant.roles = allHistoryRoles
	if p.publishRun(ctx, historyKey{k.Project, "wrong"}, h) == nil || p.store.calls != 1 {
		t.Fatal("mismatched snapshot")
	}
}

func TestHistoryRemoteGuarantees(t *testing.T) {
	ctx := t.Context()
	k := historyKey{"project", "run"}
	h := mixedHistory(t)
	p := &sharedHistory{grant: historyGrant{project: k.Project, roles: allHistoryRoles}, store: memoryHistory{records: make(map[historyKey][]byte)}}
	for _, missing := range []historyCapabilities{snapshotReads, projectIsolation, authenticatedTransport, authorizedReads, authorizedWrites, atomicPublication} {
		p.store.caps = sharedCaps &^ missing
		if missing != authorizedReads && (publishHistory(ctx, p, k, h, 0) == nil || p.store.calls != 0) {
			t.Fatal("unsafe publication", missing)
		}
		if missing != authorizedWrites && missing != atomicPublication {
			if _, err := queryHistory(ctx, p, k, 0); err == nil || err.Error() != "unsupported history guarantees" {
				t.Fatal("unsafe read", missing, err)
			}
		}
	}
}

func TestHistoryProjectIsolation(t *testing.T) {
	ctx := t.Context()
	p := &sharedHistory{store: memoryHistory{caps: sharedCaps, records: make(map[historyKey][]byte)}, grant: historyGrant{project: "project", roles: allHistoryRoles}}
	for _, project := range []string{"local:workspace", "\xff", " project", "project\x00"} {
		p.grant.project = project
		if _, err := p.readRun(ctx, historyKey{project, "run"}); !errors.Is(err, errHistoryDenied) {
			t.Errorf("invalid shared project reached storage %q", project)
		}
	}

	sqlStore := newSQLiteHistory(t)
	for _, project := range []string{"project", "other"} {
		h := mixedProjectHistory(t, project)
		p.grant.project = project
		k := historyKey{project, "run"}
		other := "other"
		if project == "other" {
			other = "project"
		}
		foreign := historyKey{other, k.Run}
		if err := p.publishRun(ctx, foreign, h); !errors.Is(err, errHistoryDenied) {
			t.Fatal("cross-project write", err)
		}
		if _, err := p.readRun(ctx, foreign); !errors.Is(err, errHistoryDenied) {
			t.Fatal("cross-project read", err)
		}
		if err := publishHistory(ctx, sqlStore, k, h, 0); err != nil {
			t.Fatal(err)
		}
		if err := publishHistory(ctx, p, k, h, 0); err != nil {
			t.Fatal(err)
		}
		if err := publishHistory(ctx, p, k, h, 0); err != nil {
			t.Fatal(err)
		}
		got, err := queryHistory(ctx, p, k, 0)
		if err != nil || got.ProjectID != project {
			t.Fatal("wrong project", err)
		}
	}
	for _, project := range []string{"project", "other"} {
		got, err := queryHistory(ctx, sqlStore, historyKey{project, "run"}, 0)
		if err != nil || got.ProjectID != project || len(got.Evidence) != 3 {
			t.Fatal("SQLite project isolation", err)
		}
	}
	if len(p.store.records) != 2 || p.store.calls != 4 {
		t.Fatal("incorrect project deduplication")
	}
	var a historyArtifacts
	data := []byte("identical")
	x, err := a.retain("project", data)
	if err != nil {
		t.Fatal(err)
	}
	y, err := a.retain("other", data)
	if err != nil || x == y || len(a) != 2 {
		t.Fatal("shared artifact")
	}
	if _, err := a.read("other", x); err == nil {
		t.Fatal("artifact from another namespace")
	}
	if _, err := a.read("project", y); err == nil {
		t.Fatal("artifact from another namespace")
	}
}
