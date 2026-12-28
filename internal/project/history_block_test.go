package project

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"testing"
	"time"
)

func TestCompressedHistoryAttempts(t *testing.T) {
	ctx := t.Context()
	p := newSQLiteHistory(t)
	for i := 1; i <= 100; i++ {
		h := mixedHistory(t)
		id := fmt.Sprint(i)
		r := h.Runs["run"]
		r.Attempt = i
		h.Runs = map[string]historyRun{id: r}
		launch := h.Processes["launch"]
		launch.RunID = id
		launch.Duration = time.Duration(i) * time.Millisecond
		launch.ExitCode = i
		h.Processes["launch"] = launch
		failure := h.Results["fail"]
		failure.Duration = &launch.Duration
		failure.Outcome = "ERROR"
		h.Results["fail"] = failure
		if err := p.publishRun(ctx, historyKey{h.ProjectID, id}, h); err != nil {
			t.Fatal(err)
		}
	}
	db, err := openDatabase(p.root, p.database, false)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var blocks int
	if err := db.QueryRow("SELECT count(*) FROM history_fact WHERE kind='process' AND substr(payload,1,2)=X'015A'").Scan(&blocks); err != nil || blocks != 100 {
		t.Fatalf("compressed process blocks %d: %v", blocks, err)
	}
	for i := 100; i > 0; i-- {
		id := fmt.Sprint(i)
		h, err := p.readRun(ctx, historyKey{"project", id})
		if err != nil {
			t.Fatal(err)
		}
		proc, obs := h.Processes["launch"], h.Results["fail"]
		if h.Runs[id].Attempt != i || proc.ExitCode != i || proc.Duration != time.Duration(i)*time.Millisecond || obs.Duration == nil || *obs.Duration != proc.Duration || obs.Outcome != "ERROR" {
			t.Fatalf("wrong attempt %d: %+v %+v", i, proc, obs)
		}
	}
	// No scan or decoding of unrelated corrupted attempts.
	if _, err := db.Exec("UPDATE history_fact SET payload=X'01' WHERE run='1'"); err != nil {
		t.Fatal(err)
	}
	if _, err := p.readRun(ctx, historyKey{"project", "2"}); err != nil {
		t.Fatal(err)
	}
}

func TestHistoryLegacyBlock(t *testing.T) {
	ctx := t.Context()
	p := newSQLiteHistory(t)
	key := historyKey{"project", "run"}
	h := mixedHistory(t)
	if err := p.publishRun(ctx, key, h); err != nil {
		t.Fatal(err)
	}
	db, err := openDatabase(p.root, p.database, false)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	// Restore each fact to its original JSON representation for a v14 fixture.
	for kind, codec := range historyCodecs(&h) {
		if codec.shared {
			continue
		}
		if err := codec.write(func(id string, value any) error {
			raw, err := json.Marshal(value)
			if err != nil {
				return err
			}
			_, err = db.Exec("UPDATE history_fact SET payload=?,checksum=? WHERE kind=? AND id=?", raw, historyChecksum(key, kind, id, raw), kind, id)
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(dropCompact); err != nil {
		t.Fatal(err)
	}
	for _, version := range []int{14, schemaVersion} {
		if version == schemaVersion {
			if err := p.publishRun(ctx, key, h); err != nil {
				t.Fatal(err)
			}
		}
		got, err := p.readRun(ctx, key)
		if err != nil || !reflect.DeepEqual(got.Processes, h.Processes) {
			t.Fatalf("schema %d: %v", version, err)
		}
		var current int
		if err := db.QueryRow("PRAGMA user_version").Scan(&current); err != nil || current != version {
			t.Fatalf("schema changed unexpectedly %d: %v", current, err)
		}
	}
}

func BenchmarkHistoryBlock(b *testing.B) {
	for _, n := range []int{1, 4, 128} {
		b.Run(fmt.Sprintf("checks=%d", n), func(b *testing.B) {
			p := historyProcess{RunID: "run", Duration: time.Second, ExitCode: 1}
			for i := range n {
				p.Checks = append(p.Checks, historyCheck{fmt.Sprintf("%x", historyChecksum(historyKey{"project", "run"}, "criterion", fmt.Sprint(i), nil)), fmt.Sprintf("%x", historyChecksum(historyKey{"project", "run"}, "mapping", fmt.Sprint(i), nil)), fmt.Sprint(i)})
			}
			raw, err := json.Marshal(p)
			if err != nil {
				b.Fatal(err)
			}
			block, err := encodeHistoryBlock(raw)
			if err != nil {
				b.Fatal(err)
			}
			b.Run("encode", func(b *testing.B) {
				b.SetBytes(int64(len(raw)))
				for b.Loop() {
					if _, err := encodeHistoryBlock(raw); err != nil {
						b.Fatal(err)
					}
				}
				b.ReportMetric(float64(len(block)), "stored-B")
			})
			b.Run("decode", func(b *testing.B) {
				b.SetBytes(int64(len(raw)))
				for b.Loop() {
					got, err := decodeHistoryBlock(block, len(raw))
					if err != nil || !bytes.Equal(got, raw) {
						b.Fatal("bad block")
					}
				}
			})
		})
	}
}

func TestHistoryBlockLimits(t *testing.T) {
	for _, size := range []int{historyCompressMin - 1, historyCompressMin, historyCompressMin + 1, historyBatchBytes + 1} {
		raw := append([]byte(`{"Reviewer":"`), bytes.Repeat([]byte("A"), size-15)...)
		raw = append(raw, '"', '}')
		if len(raw) != size {
			t.Fatal("incorrect fixture size")
		}
		stored, err := encodeHistoryBlock(raw)
		if err != nil || (len(stored) < size) != (size >= historyCompressMin) {
			t.Fatalf("threshold %d: stored %d, %v", size, len(stored), err)
		}
		if got, err := decodeHistoryBlock(stored, size); err != nil || !bytes.Equal(got, raw) {
			t.Fatalf("round trip %d: %v", size, err)
		}
		if got, err := decodeHistoryBlock(stored, size-1); err == nil || got != nil {
			t.Fatalf("ignored remaining budget at %d", size)
		}
		if size >= historyCompressMin {
			stored[len(stored)-1] ^= 1
			if got, err := decodeHistoryBlock(stored, size); err == nil || got != nil {
				t.Fatalf("ignored damaged trailer at %d", size)
			}
		}
	}
}
