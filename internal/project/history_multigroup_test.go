package project

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestHistoryMultiGroup(t *testing.T) {
	exerciseHistoryGroups(t, 2)
}

// Each operation retries the same 64 checks against 1,000 active criteria.
// Only capture, evidence and publication in two transactions are timed.
func BenchmarkHistoryMultiGroup(b *testing.B) {
	exerciseHistoryGroups(b, b.N)
}

func exerciseHistoryGroups(t testing.TB, retries int) {
	t.Helper()
	timer, benchmark := t.(*testing.B)
	if benchmark {
		timer.StopTimer()
	}
	ctx, root := t.Context(), t.TempDir()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	const database = "groups.db"
	must(initializeDatabase(ctx, root, database, "groups"))
	db, err := openDatabase(root, database, false)
	must(err)
	defer db.Close()
	reader, err := openReadOnlyDatabase(root, database)
	must(err)
	defer reader.Close()
	_, err = db.ExecContext(ctx, `
INSERT INTO requirement(id,source,source_key,external_id,title,body,line)
 VALUES(1,'orders','req','ORD','Orders','body',1);
WITH RECURSIVE seq(n) AS (SELECT 1 UNION ALL SELECT n+1 FROM seq WHERE n<1000)
INSERT INTO criterion(id,requirement_id,source_key,external_id,title,body,line)
 SELECT n,1,'ORD-'||n,'ORD-'||n,'Check','body',n+1 FROM seq`)
	must(err)
	var cfg configuration
	cfg.Project.ID = "groups"
	const width = 32
	plans := make([]VerificationPlan, 2*width)
	facts := make([]capturedEvidence, len(plans))
	results := make([]VerificationResult, len(plans))
	exit := 0
	launch := VerificationResult{Duration: time.Second, ExitCode: &exit, Outcome: "PASSED"}
	for i := range plans {
		id := fmt.Sprintf("ORD-%d", i+1)
		pkg := fmt.Sprintf("example.org/orders/pkg%d", i/width)
		plans[i] = VerificationPlan{criterionID: int64(i + 1), Requirement: "ORD", Criterion: id,
			Profile: "orders", Command: []string{"go", "test", pkg}, EvidenceType: "test", Revision: "abcdef",
			Selector: fmt.Sprintf("%s::TestCase%d", pkg, i), Approval: fingerprint(id), EnvironmentHash: fingerprint("local")}
		facts[i].context = historyContext{plans[i].Approval, fingerprint("portable" + id), fingerprint("strict" + id)}
		results[i] = launch
	}
	check := func(key historyKey, groups int) {
		t.Helper()
		must(databaseTransaction(ctx, reader, false, func(conn *sql.Conn) error {
			h, err := loadHistoryRun(ctx, conn, key)
			if err != nil {
				return err
			}
			run := h.Runs[key.Run]
			if run.Partial != (groups == 1) || len(run.Selection) != len(plans) || len(h.Criteria) != 1000 ||
				len(h.Processes) != groups || len(h.Results) != groups*width || len(h.Evidence) != groups*width {
				return fmt.Errorf("incorrect snapshot after %d groups: partial=%v selection=%d criteria=%d processes=%d results=%d evidence=%d", groups, run.Partial, len(run.Selection), len(h.Criteria), len(h.Processes), len(h.Results), len(h.Evidence))
			}
			for i, p := range plans[:groups*width] {
				link, ok := h.Evidence[facts[i].uid]
				result := h.Results[link.ResultID]
				if !ok || result.CaseID != p.Selector || result.Outcome != "PASSED" || h.Criteria[link.CriterionVersion].CriterionID != p.Criterion {
					return fmt.Errorf("incorrect attribution for %s", p.Selector)
				}
			}
			return nil
		}))
	}
	var key historyKey
	if benchmark {
		timer.StartTimer()
	}
	for attempt := range retries {
		if !benchmark && attempt == 1 {
			plans[0].Selector += "Changed"
			plans[0].Approval = fingerprint(plans[0].Selector)
			facts[0].context.Approval = plans[0].Approval
		}
		var capture *historyCapture
		for start := 0; start < len(plans); start += width {
			end := start + width
			must(databaseTransaction(ctx, db, true, func(conn *sql.Conn) error {
				if start == 0 {
					c, err := beginHistoryCapture(ctx, conn, cfg, plans, time.Now())
					if err != nil {
						return err
					}
					capture = c
					key = historyKey{cfg.Project.ID, c.invocation.ID}
				}
				if err := insertGroupEvidence(ctx, conn, plans[start:end], results[start:end], facts[start:end]); err != nil {
					return err
				}
				return capture.store(ctx, conn, plans[start:end], launch, results[start:end], facts[start:end])
			}))
			capture.recorded += width
			if !benchmark {
				check(key, end/width)
			}
		}
	}
	if !benchmark {
		var bindingCount int
		must(db.QueryRow("SELECT count(*) FROM history_definition WHERE kind=?", bindingsKind).Scan(&bindingCount))
		if bindingCount != 2 {
			t.Fatalf("expected separate bindings, got %d", bindingCount)
		}
		// Both runs should share the same immutable definitions, without
		// sharing observed attempts. A damaged catalog invalidates the run.
		rollback := errors.New("undo catalog corruption")
		err := databaseTransaction(ctx, db, true, func(conn *sql.Conn) error {
			result, err := conn.ExecContext(ctx, "UPDATE history_definition SET payload=zeroblob(length(payload)) WHERE kind='catalog-v1'")
			if err != nil {
				return err
			}
			if n, err := result.RowsAffected(); err != nil || n != 1 {
				return fmt.Errorf("wanted one shared catalog, got %d: %v", n, err)
			}
			if h, err := loadHistoryRun(ctx, conn, key); err == nil || !reflect.DeepEqual(h, historyModel{}) {
				return errors.New("accepted corrupt catalog or exposed partial history")
			}
			return rollback
		})
		if !errors.Is(err, rollback) {
			t.Fatal(err)
		}
		check(key, 2)
	}
	if benchmark {
		timer.StopTimer()
		check(key, 2)
		info, err := os.Stat(filepath.Join(root, database))
		must(err)
		timer.ReportMetric(float64(info.Size()), "db-bytes")
	}
	var d HistoryDiagnostics
	d.HistoryStorage = &HistoryStorage{}
	must(databaseTransaction(ctx, reader, false, func(conn *sql.Conn) error {
		if err := d.scanRuns(ctx, conn, cfg.Project.ID); err != nil {
			return err
		}
		return d.finishStorage(ctx, conn, cfg.Project.ID)
	}))
	if d.Runs != int64(retries) || d.PartialRuns != 0 || retries > 1 && d.DeduplicationSavedBytes == 0 {
		t.Fatalf("incorrect retry accounting: %+v %+v", d, d.HistoryStorage)
	}
	var n int
	must(reader.QueryRowContext(ctx, "SELECT count(*) FROM history_automated WHERE history_run IS NOT NULL").Scan(&n))
	if n != retries*len(plans) {
		t.Fatalf("expected %d linked attempts, got %d", retries*len(plans), n)
	}
}
