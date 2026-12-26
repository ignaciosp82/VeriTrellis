package project

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

// layeredGraph builds modules in layers: module i owns src/m<i>/** and depends on two
// modules of the previous layer, with a back edge every 97 modules to form cycles.
// Every module also owns the shared path shared/<i % overlap>.go, so files under
// shared/ fall in several overlapping modules.
func layeredGraph(tb testing.TB, modules, width, overlap int) impactGraph {
	tb.Helper()
	graph := impactGraph{modules: map[string]graphModule{}, globs: map[string][][]string{}}
	name := func(i int) string { return fmt.Sprintf("m%05d", i) }
	random := rand.New(rand.NewPCG(1, 2))
	for i := range modules {
		module := graphModule{Paths: []string{fmt.Sprintf("src/m%d/**", i), fmt.Sprintf("shared/%d.go", i%overlap)}}
		if i >= width {
			layer := i / width
			for range 2 {
				module.DependsOn = append(module.DependsOn, name((layer-1)*width+random.IntN(width)))
			}
		}
		if i%97 == 0 && i+width < modules {
			module.DependsOn = append(module.DependsOn, name(i+width))
		}
		graph.add(name(i), module)
	}
	return graph
}

// denseReach is the previous traversal: one full predecessor and distance array per file.
func denseReach(graph impactGraph, file string) (previous, distance []int32) {
	index := newImpactIndex(graph)
	seeds := index.containing(file)
	if len(seeds) == 0 {
		return nil, nil
	}
	previous, distance = make([]int32, len(index.names)), make([]int32, len(index.names))
	for i := range previous {
		previous[i] = -1
	}
	queue := slices.Clone(seeds)
	for _, seed := range seeds {
		previous[seed] = -2
	}
	for len(queue) != 0 {
		current := queue[0]
		queue = queue[1:]
		for _, next := range index.dependents[current] {
			if previous[next] != -1 {
				continue
			}
			previous[next], distance[next] = current, distance[current]+1
			queue = append(queue, next)
		}
	}
	return previous, distance
}

func reachFiles(kind string, files, modules int) []string {
	var result []string
	for i := range files {
		switch kind {
		case "one-module":
			result = append(result, fmt.Sprintf("src/m7/file%d.go", i))
		case "overlapping":
			result = append(result, fmt.Sprintf("shared/%d.go", i%50), fmt.Sprintf("src/m%d/f.go", i%modules))
		case "distinct":
			result = append(result, fmt.Sprintf("src/m%d/f.go", (i*7919)%modules))
		}
	}
	return result
}

// TestSharedImpactReach compares the shared, compact traversals with the previous
// dense traversal for every file and module, on a graph with cycles, overlapping
// modules and files outside the graph, and checks that files in the same modules
// share one traversal.
func TestSharedImpactReach(t *testing.T) {
	t.Run("prefix membership", checkImpactPrefixMembership)
	graph := layeredGraph(t, 600, 40, 50)
	files := append(reachFiles("overlapping", 120, 600), reachFiles("one-module", 30, 600)...)
	files = append(files, "outside.txt", "src/m3/a.go", "src/m3/b.go")
	reach := newImpactReach(graph, files)
	for _, file := range files {
		previous, distance := denseReach(graph, file)
		state := reach.reached[file]
		if previous == nil {
			if state != nil || reach.covered[file] {
				t.Fatalf("%s is outside the graph but has a traversal", file)
			}
			continue
		}
		for module := range previous {
			gotPrevious, gotDistance, ok := state.lookup(int32(module))
			if ok != (previous[module] != -1) || ok && (gotPrevious != previous[module] || gotDistance != distance[module]) {
				t.Fatalf("%s, module %d: got %d/%d/%v, want %d/%d", file, module, gotPrevious, gotDistance, ok, previous[module], distance[module])
			}
		}
	}
	if reach.reached["src/m3/a.go"] != reach.reached["src/m3/b.go"] || reach.reached["src/m7/file0.go"] != reach.reached["src/m7/file29.go"] {
		t.Fatal("files in the same modules do not share a traversal")
	}
	if reach.reached["src/m3/a.go"] == reach.reached["src/m7/file0.go"] {
		t.Fatal("files in different modules share a traversal")
	}
}

// BenchmarkImpactReach measures allocations for 5,000 changed files on 20,000 modules.
func BenchmarkImpactReach(b *testing.B) {
	graph := layeredGraph(b, 20000, 200, 50)
	for _, kind := range []string{"one-module", "overlapping", "distinct"} {
		files := reachFiles(kind, 5000, 20000)
		b.Run(kind, func(b *testing.B) {
			for range b.N {
				reach := newImpactReach(graph, files)
				reach.best("src/m19999/x.go", "src/m10000/y.go")
			}
		})
	}
}

func checkImpactPrefixMembership(t *testing.T) {
	graph := impactGraph{modules: map[string]graphModule{}, globs: map[string][][]string{}}
	for name, paths := range map[string][]string{
		"exact":  {"src/ui/a.go", "src/ui/**"},
		"nested": {"src/ui/view/**", "src/ui/*.go"},
		"shared": {"src/**/a.go", "src/*/*.go"},
		"global": {"**/*.go", "*/ui/**"},
		"routes": {"src/[id]/**", "src/?/file"},
	} {
		graph.add(name, graphModule{Paths: paths})
	}
	index := newImpactIndex(graph)
	for _, file := range []string{"src/ui", "src/ui/a.go", "src/ui/view", "src/ui/view/a.go", "src/[id]/file", "src/i/file", "src/uix/x", "lib/ui/a.go", "a.go", "none"} {
		var want []int32
		for i, name := range index.names {
			for _, glob := range graph.globs[name] {
				if matchesSpecPath(glob, strings.Split(file, "/"), false) {
					want = append(want, int32(i))
					break
				}
			}
		}
		if got := index.containing(file); !slices.Equal(got, want) {
			t.Errorf("%s: got %v, full scan %v", file, got, want)
		}
	}
}
