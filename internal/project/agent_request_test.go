package project

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"
)

// TestRequestOutcomeWaits records the outcome of an approved request although
// another verification takes the database while the request finishes.
func TestRequestOutcomeWaits(t *testing.T) {
	defer func(timeout time.Duration) { databaseBusyTimeout = timeout }(databaseBusyTimeout)
	databaseBusyTimeout = 20 * time.Millisecond

	for name, canceled := range map[string]bool{"running": false, "canceled": true} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			cfg := configuration{}
			cfg.Project.Name, cfg.Storage.Database = "orders", "state.db"
			if err := initializeDatabase(t.Context(), root, cfg.Storage.Database, cfg.Project.Name); err != nil {
				t.Fatal(err)
			}
			request := AgentRequest{Kind: RequestKindVerification, State: RequestPending, Revision: "head", Requirement: "R-1", Reason: "Check"}
			if err := recordRequest(t.Context(), root, cfg, &request); err != nil {
				t.Fatal(err)
			}
			other, err := openDatabase(root, cfg.Storage.Database, false)
			if err != nil {
				t.Fatal(err)
			}
			defer other.Close()
			lock, err := other.Conn(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			defer lock.Close()

			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			released := make(chan error, 1)
			plan := RequestPlan{Request: request, root: root, cfg: cfg}
			done, err := plan.complete(ctx, plan.Approval(), func(*AgentRequest) error {
				if canceled {
					cancel()
					released <- nil
					return ctx.Err()
				}
				if _, err := lock.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
					return err
				}
				waiting := request
				waiting.Requirement = "R-2"
				if err := recordRequest(ctx, root, cfg, &waiting); !errors.Is(err, errDatabaseBusy) {
					t.Errorf("unexpected error while the database is held: %v", err)
				}
				time.AfterFunc(200*time.Millisecond, func() {
					_, err := lock.ExecContext(context.Background(), "ROLLBACK")
					released <- err
				})
				return nil
			})
			if err := <-released; err != nil {
				t.Fatal(err)
			}
			want := RequestCompleted
			if canceled {
				want = RequestInterrupted
			}
			if canceled != errors.Is(err, context.Canceled) || !canceled && err != nil || done.State != want {
				t.Fatalf("unexpected outcome: %s %v", done.State, err)
			}
			var stored string
			db, err := openReadOnlyDatabase(root, cfg.Storage.Database)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			if err := databaseTransaction(t.Context(), db, false, func(conn *sql.Conn) error {
				return conn.QueryRowContext(t.Context(), "SELECT state FROM agent_request WHERE request_uid = ?", request.ID).Scan(&stored)
			}); err != nil || stored != want {
				t.Fatalf("stored state %q: %v", stored, err)
			}
		})
	}
}
