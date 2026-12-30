package project

import (
	"fmt"
	"strings"
	"testing"
)

// Run one width at a time with -benchtime=1x in a fresh process. Peak RSS
// includes fixture setup and a count check, without reconstructing snapshots.
func BenchmarkHistoryGroupMemory(b *testing.B) {
	for _, checks := range []int{512, 2000, 8000} {
		b.Run(fmt.Sprintf("checks%d", checks), func(b *testing.B) {
			b.StopTimer()
			for range b.N {
				benchmarkHistorySample(b, schemaVersion, 5, checks, nil)
			}
		})
	}
}

func checkGroupMemorySample(b *testing.B, root string, runs, checks int) bool {
	if b == nil || !strings.HasPrefix(b.Name(), "BenchmarkHistoryGroupMemory/") {
		return false
	}
	db, err := openReadOnlyDatabase(root, "history.db")
	if err != nil {
		b.Fatal(err)
	}
	defer db.Close()
	var groups, links, evidence, failed int
	err = db.QueryRow(`SELECT (SELECT count(*) FROM history_compact_group),
 (SELECT count(*) FROM history_compact_link), count(*),sum(result='FAILED')
 FROM verification_evidence`).Scan(&groups, &links, &evidence, &failed)
	if err != nil || groups != runs || evidence != runs*checks || links != evidence || failed != runs {
		b.Fatalf("groups=%d links=%d evidence=%d failed=%d err=%v", groups, links, evidence, failed, err)
	}
	var manual, inconsistent int
	err = db.QueryRow(`SELECT (SELECT count(*) FROM manual_evidence),count(*)
 FROM verification_evidence WHERE criterion_id != ((id-1)%?1)+1
 OR result != CASE WHEN (id-1)/?1 = criterion_id-1 THEN 'FAILED' ELSE 'PASSED' END`, checks).Scan(&manual, &inconsistent)
	if err != nil || manual != runs || inconsistent != 0 {
		b.Fatalf("manual=%d inconsistent=%d err=%v", manual, inconsistent, err)
	}
	return true
}
