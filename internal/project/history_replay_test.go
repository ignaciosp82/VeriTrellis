package project

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// BenchmarkSnapshotReplay reads an existing native million-outcome benchmark
// file. Discover keys separately and open a fresh connection for each pass.
func BenchmarkSnapshotReplay(b *testing.B) {
	path := os.Getenv("VT_BENCH_REPLAY")
	if path == "" {
		b.Skip("set VT_BENCH_REPLAY to a native benchmark database")
	}
	ctx := b.Context()
	must := func(err error) {
		b.Helper()
		if err != nil {
			b.Fatal(err)
		}
	}
	open := func() *sql.DB {
		db, err := openReadOnlyDatabase(filepath.Dir(path), filepath.Base(path))
		must(err)
		return db
	}
	db := open()
	rows, err := db.Query("SELECT project,run FROM history_compact_group ORDER BY id DESC LIMIT 100")
	must(err)
	var keys []historyKey
	for rows.Next() {
		var key historyKey
		must(rows.Scan(&key.Project, &key.Run))
		keys = append(keys, key)
	}
	must(rows.Err())
	must(db.Close())
	if len(keys) != 100 {
		b.Fatal("expected 100 snapshots")
	}
	totals := make(map[string]time.Duration)
	b.ResetTimer()
	for range b.N {
		for _, metric := range []string{"first-ms", "repeat-ms"} {
			start := time.Now()
			db := open()
			visited := 0
			must(databaseTransaction(ctx, db, false, func(conn *sql.Conn) error {
				return visitHistoryRuns(ctx, conn, keys, func(i int, h historyModel) error {
					if i != visited || len(h.Evidence) != 2000 || len(h.Results) != 2000 || h.Runs[keys[i].Run].Partial {
						b.Fatal("incomplete replay")
					}
					visited++
					return nil
				})
			}))
			must(db.Close())
			if visited != 100 {
				b.Fatal("missing snapshot")
			}
			totals[metric] += time.Since(start)
		}
	}
	for metric, elapsed := range totals {
		b.ReportMetric(float64(elapsed)/float64(time.Millisecond)/float64(b.N), metric)
	}
}
