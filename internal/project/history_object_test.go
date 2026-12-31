package project

import (
	"fmt"
	"slices"
	"testing"
)

func TestHistoryObjects(t *testing.T) {
	h := mixedHistory(t)
	scope := h.Scopes["scope"]
	slices.Reverse(scope.Members)
	if err := h.validate(); err != nil {
		t.Fatal(err)
	}
	before := slices.Clone(scope.Members)
	if err := h.recordScope("scope", scope.Revision, scope.Members); err != nil || !slices.Equal(before, scope.Members) {
		t.Fatalf("restored scope replay: %v", err)
	}
	var profiles versions[historyProfile]
	p := historyProfile{"a", "bc"}
	id := profiles.retain("p", p)
	if id != "82f409f3c35ea45267c5f955ec8781b133cdde4a9533419bc265636256d8244b" {
		t.Fatalf("unexpected canonical ID %q", id)
	}
	if profiles.retain("p", p) != id || len(profiles) != 1 {
		t.Fatal("duplicate profile")
	}
	for _, other := range []string{definitionID("p", historyProfile{"ab", "c"}), definitionID("q", p), definitionID("p", requirementVersion{"a", "bc"}), objectID("p", "profile", 2, frameText(frameText(nil, "a"), "bc"))} {
		if other == id || other == "" {
			t.Fatal("object domains not separated")
		}
	}
	for _, bad := range []string{"\xff", "\xfe"} {
		if profiles.retain("p", historyProfile{bad, "bc"}) != "" || len(profiles) != 1 {
			t.Fatal("accepted malformed text")
		}
	}
	profiles[id] = historyProfile{"changed", "bc"}
	if profiles.intact("p") || profiles.retain("p", p) != "" || profiles[id].Name != "changed" {
		t.Fatal("damaged profile silently accepted or overwritten")
	}
	var artifacts historyArtifacts
	data := []byte{0, 255, 1}
	key, err := artifacts.retain("p", data)
	if err != nil {
		t.Fatal(err)
	}
	data[0] = 4
	got, err := artifacts.read("p", key)
	if err != nil || got[0] != 0 {
		t.Fatal("aliased input")
	}
	got[0] = 5
	if _, err := artifacts.read("q", key); err == nil {
		t.Fatal("cross-project read")
	}
	original := []byte{0, 255, 1}
	if again, err := artifacts.retain("p", original); err != nil || again != key || len(artifacts) != 1 {
		t.Fatal("artifact replay")
	}
	artifacts[artifactKey{"p", key}][0] = 6
	if _, err := artifacts.read("p", key); err == nil {
		t.Fatal("corrupt read")
	}
	if _, err := artifacts.retain("p", original); err == nil || artifacts[artifactKey{"p", key}][0] != 6 {
		t.Fatal("corrupt write")
	}
}

func BenchmarkHistoryArtifactReplay(b *testing.B) {
	for _, size := range []int{1024, 1 << 20} {
		b.Run(fmt.Sprintf("%d", size), func(b *testing.B) {
			data := make([]byte, size)
			var store historyArtifacts
			if _, err := store.retain("p", data); err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			b.SetBytes(int64(size))
			for b.Loop() {
				if _, err := store.retain("p", data); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
