package project

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func benchmarkSchemas() []int {
	// Removing additive tables can recover schema 12 only from a rowid layout.
	if shortHistoryKey {
		return []int{schemaVersion}
	}
	return []int{12, schemaVersion}
}

// Use -benchtime=1x to report one fresh database per sample. Only the writes
// are on Go's benchmark timer. The normalized read uses known run IDs, newest
// first, so it includes full decoding and validation but no run discovery.
func BenchmarkHistoryStore(b *testing.B) {
	runs, checks := 100, 100
	if os.Getenv("VT_BENCH_HISTORY_MILLION") == "1" {
		runs, checks = 500, 2000
	}
	for _, schema := range benchmarkSchemas() {
		b.Run(fmt.Sprintf("schema%d", schema), func(b *testing.B) {
			b.StopTimer()
			totals := make(map[string]float64)
			for range b.N {
				benchmarkHistorySample(b, schema, runs, checks, totals)
			}
			for label, total := range totals {
				b.ReportMetric(total/float64(b.N), label)
			}
		})
	}
}

func TestHistoryStorageWorkload(t *testing.T) {
	for _, schema := range benchmarkSchemas() {
		t.Run(fmt.Sprintf("schema%d", schema), func(t *testing.T) {
			benchmarkHistorySample(t, schema, 8, 8, nil)
		})
	}
}

// Each run rotates the failed check. Workloads require checks >= runs.
func benchmarkHistorySample(b testing.TB, schema, runs, checks int, totals map[string]float64) {
	historySample(b, schema, runs, checks, totals, false)
}

func TestCompactSharedResult(t *testing.T) {
	historySample(t, schemaVersion, 6, 8, nil, true)
}

func historySample(b testing.TB, schema, runs, checks int, totals map[string]float64, shared bool) {
	timer, _ := b.(*testing.B)
	report := func(value float64, label string) {
		if totals != nil {
			totals[label] += value
		}
	}
	ctx, root := b.Context(), b.TempDir()
	// The opt-in locality benchmark uses one requirement per criterion and
	// retains the closed file for subsequent CLI reads. Never replace a file.
	export := ""
	if timer != nil && schema == schemaVersion {
		export = os.Getenv("VT_BENCH_HISTORY_EXPORT")
	}
	must := func(err error) {
		b.Helper()
		if err != nil {
			b.Fatal(err)
		}
	}
	must(initializeDatabase(ctx, root, "history.db", "benchmark"))
	db, err := openDatabase(root, "history.db", false)
	must(err)
	defer db.Close()
	if schema == 12 {
		_, err = db.Exec(dropHistorySchema + " PRAGMA user_version=12; VACUUM;")
		must(err)
	}
	var version int
	must(db.QueryRow("PRAGMA user_version").Scan(&version))
	if version != schema {
		b.Fatalf("benchmark layout %d, expected %d", version, schema)
	}
	plans := make([]VerificationPlan, checks)
	facts := make([]capturedEvidence, checks)
	results := make([]VerificationResult, checks)
	exit := 1
	launch := VerificationResult{Duration: time.Second, ExitCode: &exit}
	must(databaseTransaction(ctx, db, true, func(conn *sql.Conn) error {
		if _, err := conn.ExecContext(ctx, `INSERT INTO requirement(id,source,source_key,external_id,title,body,line)
 VALUES(1,'spec','req','REQ','Repeated','body',1)`); err != nil {
			return err
		}
		for i := range plans {
			id := fmt.Sprintf("REQ-%03d", i)
			reqID, req := 1, "REQ"
			if export != "" && i > 0 {
				reqID, req = i+1, fmt.Sprintf("R-%d", i)
				if _, err := conn.ExecContext(ctx, `INSERT INTO requirement(id,source,source_key,external_id,title,body,line) VALUES(?,'spec',?,?,'Repeated','body',1)`, reqID, req, req); err != nil {
					return err
				}
			}
			if _, err := conn.ExecContext(ctx, `INSERT INTO criterion(id,requirement_id,source_key,external_id,title,body,line)
 VALUES(?,?,?,?, 'Check','body',2)`, i+1, reqID, id, id); err != nil {
				return err
			}
			plans[i] = VerificationPlan{criterionID: int64(i + 1), Requirement: req, Criterion: id, Profile: "local",
				Command: []string{"test"}, EvidenceType: "test", Revision: "abcdef", Selector: "test::" + id, Approval: fingerprint(id), EnvironmentHash: fingerprint("local")}
			facts[i].context = historyContext{plans[i].Approval, fingerprint("portable" + id), fingerprint("strict" + id)}
		}
		return nil
	}))

	expectedResults := checks
	if shared {
		// The last two checks share a passing selector, outside the
		// range of rotating failures. Each still needs its own evidence.
		plans[checks-1].Selector = plans[checks-2].Selector
		expectedResults--
	}
	var cfg configuration
	cfg.Project.ID = "benchmark"
	keys := make([]historyKey, runs)
	if timer != nil {
		timer.StartTimer()
	}
	for run := range runs {
		must(databaseTransaction(ctx, db, true, func(conn *sql.Conn) error {
			if run == runs/2 {
				if _, err := conn.ExecContext(ctx, "UPDATE criterion SET body='changed' WHERE id=1"); err != nil {
					return err
				}
				plans[0].Approval = fingerprint("changed")
				facts[0].context.Approval = plans[0].Approval
			}
			if _, err := conn.ExecContext(ctx, `INSERT INTO manual_evidence
 (criterion_id,revision,context_hash,author,description,result,evidence_uid)
 VALUES(1,'abcdef','context','Alice','review','PASSED',lower(hex(randomblob(16))))`); err != nil {
				return err
			}
			var capture *historyCapture
			if schema == schemaVersion {
				c, err := beginHistoryCapture(ctx, conn, cfg, plans, time.Now())
				if err != nil {
					return err
				}
				capture = c
				keys[run] = historyKey{cfg.Project.ID, c.invocation.ID}
			}
			// Keep the original single-row writer as the schema 12 baseline.
			for i, p := range plans {
				result := "PASSED"
				if i == run {
					result = "FAILED"
				}
				results[i] = VerificationResult{Outcome: result, Duration: launch.Duration, ExitCode: launch.ExitCode}
				if capture != nil {
					continue
				}
				err := conn.QueryRowContext(ctx, `INSERT INTO verification_evidence
 (criterion_id,revision,selector,profile,plan_hash,environment_hash,command_json,result,exit_code,duration_ms,evidence_type,evidence_origin,
 evidence_uid,context_portable,context_strict,failure_kind,scan_json,mutation_json)
 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,lower(hex(randomblob(16))),?,?,?,?,?)
 RETURNING id,evidence_uid`, p.criterionID, p.Revision, p.Selector, p.Profile, p.Approval, p.EnvironmentHash, `["test"]`, result, exit, 1000, "test", "local",
					facts[i].context.Portable, facts[i].context.Strict, "", "", "").Scan(&results[i].ID, &facts[i].uid)
				if err != nil {
					return err
				}
			}
			if capture != nil {
				if err := insertGroupEvidence(ctx, conn, plans, results, facts); err != nil {
					return err
				}
				return capture.store(ctx, conn, plans, launch, results, facts)
			}
			return nil
		}))
	}
	if timer != nil {
		timer.StopTimer()
	}
	if timer == nil && schema == schemaVersion {
		checkCompactCorruption(b, db, keys[0])
		checkSequentialCorruption(b, db, keys[0], keys[1])
		if shared {
			checkPositionReplay(b, db, keys[0])
			checkReversedLinks(b, db, keys[0])
		}
	}
	must(db.Close())
	if checkGroupMemorySample(timer, root, runs, checks) {
		return
	}
	info, err := os.Stat(filepath.Join(root, "history.db"))
	must(err)
	report(float64(info.Size()), "db-bytes")

	reader, err := openReadOnlyDatabase(root, "history.db")
	must(err)
	defer reader.Close()
	if schema == schemaVersion {
		for _, label := range []string{"first-ms", "repeat-ms"} {
			start := time.Now()
			latest := slices.Clone(keys[max(0, runs-100):])
			slices.Reverse(latest)
			must(visitHistoryRuns(ctx, reader, latest, func(i int, h historyModel) error {
				run := runs - 1 - i
				if len(h.Results) != expectedResults || len(h.Evidence) != checks || h.Runs[keys[run].Run].Partial {
					return fmt.Errorf("incomplete run %d", run)
				}
				for _, r := range h.Results {
					expected := "PASSED"
					if r.CaseID == plans[run].Selector {
						expected = "FAILED"
					}
					if r.Outcome != expected {
						return fmt.Errorf("wrong outcome in run %d", run)
					}
				}
				return nil
			}))
			report(float64(time.Since(start))/float64(time.Millisecond), label)
		}
		d := HistoryDiagnostics{HistoryStorage: &HistoryStorage{}}
		must(databaseTransaction(ctx, reader, false, func(conn *sql.Conn) error {
			if err := d.scanRuns(ctx, conn, cfg.Project.ID); err != nil {
				return err
			}
			return d.finishStorage(ctx, conn, cfg.Project.ID)
		}))
		if d.Runs != int64(runs) || d.PartialRuns != 0 {
			b.Fatalf("unexpected runs: %+v", d)
		}
		report(float64(d.CompressionSavedBytes), "compression-bytes")
		report(float64(d.DeduplicationSavedBytes), "reuse-bytes")
		report(float64(d.LogicalBytes), "logical-bytes")
		var links int
		must(reader.QueryRow("SELECT count(*) FROM history_compact_link").Scan(&links))
		if links != runs*checks {
			b.Fatalf("links: %d", links)
		}
	}
	var manual int
	must(reader.QueryRow("SELECT count(*) FROM manual_evidence").Scan(&manual))
	if manual != runs {
		b.Fatalf("manual: %d", manual)
	}
	var inconsistent int
	must(reader.QueryRow(`SELECT count(*) FROM verification_evidence WHERE criterion_id != ((id-1)%?1)+1
 OR result != CASE WHEN (id-1)/?1 = criterion_id-1 THEN 'FAILED' ELSE 'PASSED' END`, checks).Scan(&inconsistent))
	if inconsistent != 0 {
		b.Fatalf("unexpected evidence in %d rows", inconsistent)
	}
	var total, failed int
	must(reader.QueryRow("SELECT count(*),sum(result='FAILED') FROM verification_evidence").Scan(&total, &failed))
	if total != runs*checks || failed != runs {
		b.Fatalf("unexpected totals: %d outcomes and %d failures", total, failed)
	}
	if timer == nil && schema == schemaVersion {
		must(reader.Close())
		checkTemplateIsolation(b, root, keys[:2])
	}
	if export != "" {
		must(reader.Close())
		must(os.Link(filepath.Join(root, "history.db"), export))
	}
}
