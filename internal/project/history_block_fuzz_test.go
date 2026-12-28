package project

import (
	"bytes"
	"testing"
)

// Exercise both valid and malformed blocks with a small independent read budget.
// A successful decode must match the declared size and survive re-encoding.
func FuzzHistoryBlock(f *testing.F) {
	const budget = 64 << 10
	raw := append([]byte("{"), bytes.Repeat([]byte("abcd"), 1000)...)
	block, err := encodeHistoryBlock(raw)
	if err != nil {
		f.Fatal(err)
	}
	f.Add(block)
	f.Add(block[:len(block)-1])
	f.Add([]byte("{}"))
	f.Add([]byte(historyBlockPrefix + "\xff\xff\xff\xffx"))
	f.Fuzz(func(t *testing.T, data []byte) {
		got, err := decodeHistoryBlock(data, budget)
		if err != nil {
			if got != nil {
				t.Fatal("partial output on failure")
			}
			return
		}
		n, _, err := historyBlockSize(data, len(data))
		if err != nil || len(got) != n || n > budget {
			t.Fatal("incorrect decoded length")
		}
		if _, err := decodeHistoryBlock(data, n-1); err == nil {
			t.Fatal("ignored remaining budget")
		}
		encoded, err := encodeHistoryBlock(got)
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := decodeHistoryBlock(encoded, budget)
		if err != nil || !bytes.Equal(got, decoded) {
			t.Fatalf("round trip: %v", err)
		}
	})
}
