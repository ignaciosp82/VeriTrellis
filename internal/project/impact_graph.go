package project

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const (
	maxGraphBytes   = 10 << 20
	maxGraphModules = 20000
)

// InferredImpact explains why a criterion is a candidate through the dependency graph.
type InferredImpact struct {
	Requirement string   `json:"requirement"`
	Criterion   string   `json:"criterion"`
	Origin      string   `json:"origin"`
	Path        []string `json:"path"`
}

// Unknown impact reasons reported when a dependency graph is configured.
const (
	UnknownNotInGraph         = "not_in_graph"
	UnknownNoLinkedDependents = "no_linked_dependents"
)

type graphModule struct {
	Paths     []string `json:"paths"`
	DependsOn []string `json:"depends_on,omitempty"`
}

type impactGraph struct {
	modules map[string]graphModule
	globs   map[string][][]string
}

// validateImpactSetting checks the configured graph path without reading it.
func validateImpactSetting(graph string) error {
	if graph == "" {
		return nil
	}
	if !filepath.IsLocal(graph) || strings.Contains(graph, `\`) || path.Clean(graph) != graph {
		return fmt.Errorf("impact.graph %q must be a clean project-relative path", graph)
	}
	return nil
}

func parseImpactGraph(data []byte) (impactGraph, error) {
	if len(data) > maxGraphBytes {
		return impactGraph{}, fmt.Errorf("the dependency graph exceeds %d bytes", maxGraphBytes)
	}
	var file struct {
		Version *int                   `json:"version"`
		Modules map[string]graphModule `json:"modules"`
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&file); err != nil {
		return impactGraph{}, fmt.Errorf("read the dependency graph: %w", err)
	}
	if err := decoder.Decode(new(json.RawMessage)); !errors.Is(err, io.EOF) {
		return impactGraph{}, errors.New("the dependency graph must hold one JSON object")
	}
	if file.Version == nil || *file.Version != 1 {
		return impactGraph{}, errors.New("the dependency graph must declare version 1")
	}
	if len(file.Modules) > maxGraphModules {
		return impactGraph{}, fmt.Errorf("the dependency graph has more than %d modules", maxGraphModules)
	}
	graph := impactGraph{modules: make(map[string]graphModule, len(file.Modules)), globs: map[string][][]string{}}
	for _, name := range slices.Sorted(maps.Keys(file.Modules)) {
		module := file.Modules[name]
		if strings.TrimSpace(name) == "" {
			return impactGraph{}, errors.New("dependency graph module names must be nonempty")
		}
		if len(module.Paths) == 0 {
			return impactGraph{}, fmt.Errorf("dependency graph module %q has no paths", name)
		}
		for _, pattern := range module.Paths {
			if !filepath.IsLocal(pattern) || strings.Contains(pattern, `\`) || path.Clean(pattern) != pattern {
				return impactGraph{}, fmt.Errorf("dependency graph module %q: path %q must be a clean project-relative pattern", name, pattern)
			}
			for segment := range strings.SplitSeq(pattern, "/") {
				if _, err := path.Match(segment, ""); err != nil {
					return impactGraph{}, fmt.Errorf("dependency graph module %q: invalid pattern %q: %w", name, pattern, err)
				}
			}
		}
		for _, dependency := range module.DependsOn {
			if _, ok := file.Modules[dependency]; !ok {
				return impactGraph{}, fmt.Errorf("dependency graph module %q depends on missing module %q", name, dependency)
			}
		}
		graph.add(name, module)
	}
	return graph, nil
}

func (graph *impactGraph) add(name string, module graphModule) {
	current := graph.modules[name]
	for _, pattern := range module.Paths {
		if !slices.Contains(current.Paths, pattern) {
			current.Paths = append(current.Paths, pattern)
			graph.globs[name] = append(graph.globs[name], strings.Split(pattern, "/"))
		}
	}
	for _, dependency := range module.DependsOn {
		if !slices.Contains(current.DependsOn, dependency) {
			current.DependsOn = append(current.DependsOn, dependency)
		}
	}
	graph.modules[name] = current
}

// merge adds the modules and edges of other, so a dependency present at either revision propagates.
func (graph *impactGraph) merge(other impactGraph) {
	for _, name := range slices.Sorted(maps.Keys(other.modules)) {
		graph.add(name, other.modules[name])
	}
}

// readImpactGraph loads the configured graph from the given revisions and merges them.
// It fails when the graph is missing or invalid at the first revision and reports which
// revisions supplied it. A later revision only adds edges, so a graph that is missing there
// is skipped and an invalid one is skipped with a warning: otherwise the commit that fixes a
// broken graph could not be compared with its parent.
func readImpactGraph(ctx context.Context, root, graphPath string, revisions ...string) (impactGraph, []string, []string, error) {
	var merged impactGraph
	var used, warnings []string
	for i, revision := range revisions {
		data, err := readGitBlob(ctx, root, revision+":"+graphPath, maxGraphBytes)
		if errors.Is(err, errBlobTooLarge) {
			err = fmt.Errorf("impact.graph %q at %s exceeds %d bytes", graphPath, shortRevision(revision), maxGraphBytes)
			if i == 0 {
				return impactGraph{}, nil, nil, err
			}
			warnings = append(warnings, err.Error()+"; ignored")
			continue
		}
		if err != nil {
			if i == 0 {
				return impactGraph{}, nil, nil, fmt.Errorf("impact.graph %q is not committed at %s", graphPath, shortRevision(revision))
			}
			continue
		}
		graph, err := parseImpactGraph(data)
		if err != nil {
			err = fmt.Errorf("impact.graph %q at %s: %w", graphPath, shortRevision(revision), err)
			if i == 0 {
				return impactGraph{}, nil, nil, err
			}
			warnings = append(warnings, err.Error()+"; ignored")
			continue
		}
		if merged.modules == nil {
			merged = graph
		} else {
			merged.merge(graph)
		}
		used = append(used, revision)
	}
	return merged, used, warnings, nil
}

var errBlobTooLarge = errors.New("blob too large")

// readGitBlob reads a committed regular file without loading more than limit bytes.
func readGitBlob(ctx context.Context, root, object string, limit int64) ([]byte, error) {
	env := gitReadEnvironment(ctx, root)
	git := func(args ...string) *exec.Cmd {
		cmd := exec.CommandContext(ctx, "git", args...)
		cmd.Dir, cmd.Env = root, env
		return cmd
	}
	kind, err := git("cat-file", "-t", object).Output()
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(string(kind)) != "blob" {
		return nil, fmt.Errorf("%s is not a file", object)
	}
	size, err := git("cat-file", "-s", object).Output()
	if err != nil {
		return nil, err
	}
	if n, err := strconv.ParseInt(strings.TrimSpace(string(size)), 10, 64); err != nil || n > limit {
		return nil, errBlobTooLarge
	}
	cmd := git("cat-file", "blob", object)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	data, readErr := io.ReadAll(io.LimitReader(stdout, limit+1))
	if err := cmd.Wait(); err != nil {
		return nil, err
	}
	if readErr != nil {
		return nil, readErr
	}
	if int64(len(data)) > limit {
		return nil, errBlobTooLarge
	}
	return data, nil
}

func shortRevision(revision string) string {
	if len(revision) > 12 {
		return revision[:12]
	}
	return revision
}

// impactIndex numbers modules in name order so traversal state fits in flat arrays.
type impactIndex struct {
	names      []string
	dependents [][]int32
	exact      map[string][]int32 // literal path -> modules
	// Patterns grouped by their longest literal directory prefix; "" holds those starting with a wildcard.
	wildcards map[string][]moduleGlob
}

type moduleGlob struct {
	module int32
	glob   []string
}

func newImpactIndex(graph impactGraph) impactIndex {
	index := impactIndex{names: slices.Sorted(maps.Keys(graph.modules)), exact: map[string][]int32{}, wildcards: map[string][]moduleGlob{}}
	position := make(map[string]int32, len(index.names))
	for i, name := range index.names {
		position[name] = int32(i)
	}
	index.dependents = make([][]int32, len(index.names))
	for i, name := range index.names {
		module := graph.modules[name]
		for _, dependency := range module.DependsOn {
			at := position[dependency]
			index.dependents[at] = append(index.dependents[at], int32(i))
		}
		for _, pattern := range module.Paths {
			if strings.ContainsAny(pattern, "*?[") {
				glob := strings.Split(pattern, "/")
				// A wildcard or escape ends the guaranteed literal prefix.
				end := strings.IndexAny(pattern, `*?[\`)
				key := pattern[:max(0, strings.LastIndexByte(pattern[:end], '/'))]
				index.wildcards[key] = append(index.wildcards[key], moduleGlob{int32(i), glob})
			} else if !slices.Contains(index.exact[pattern], int32(i)) {
				index.exact[pattern] = append(index.exact[pattern], int32(i))
			}
		}
	}
	return index
}

// containing returns the modules whose paths match file, in name order.
func (index impactIndex) containing(file string) []int32 {
	modules := slices.Clone(index.exact[file])
	if len(index.wildcards) != 0 {
		segments := strings.Split(file, "/")
		// Include the full path because a trailing ** can match zero segments.
		for key := file; ; {
			for _, wildcard := range index.wildcards[key] {
				if !slices.Contains(modules, wildcard.module) && matchesSpecPath(wildcard.glob, segments, false) {
					modules = append(modules, wildcard.module)
				}
			}
			if key == "" {
				break
			}
			key = key[:max(0, strings.LastIndexByte(key, '/'))]
		}
	}
	slices.Sort(modules)
	return modules
}

// impactReach records, for each changed file, the modules reached through reverse dependencies.
// Files whose paths fall in the same modules share one traversal.
type impactReach struct {
	index   impactIndex
	files   []string
	covered map[string]bool
	reached map[string]*fileReach
	linked  map[string]bool // file -> reaches an explicit anchor
	anchors map[string][]string
}

// fileReach lists the modules one traversal reached, in module order, with the
// breadth-first predecessor of each (-2 for a seed) and its distance from the seeds.
// Only reached modules are kept, so memory follows the reached part of the graph.
type fileReach struct {
	modules, previous, distance []int32
}

// lookup returns the predecessor and distance of module, or false if it was not reached.
func (state *fileReach) lookup(module int32) (previous, distance int32, ok bool) {
	at, found := slices.BinarySearch(state.modules, module)
	if !found {
		return 0, 0, false
	}
	return state.previous[at], state.distance[at], true
}

func newImpactReach(graph impactGraph, files []string) *impactReach {
	index := newImpactIndex(graph)
	reach := &impactReach{index: index, files: files, covered: map[string]bool{},
		reached: map[string]*fileReach{}, linked: map[string]bool{}, anchors: map[string][]string{}}
	// One dense working pair serves every traversal; each result is copied out compactly.
	previous := make([]int32, len(index.names))
	distance := make([]int32, len(index.names))
	for i := range previous {
		previous[i] = -1
	}
	traversals := map[string]*fileReach{}
	var seen []int32
	for _, file := range files {
		seeds := index.containing(file)
		reach.covered[file] = len(seeds) != 0
		if len(seeds) == 0 || reach.reached[file] != nil {
			continue
		}
		key := fmt.Sprint(seeds)
		if state := traversals[key]; state != nil {
			reach.reached[file] = state
			continue
		}
		seen = append(seen[:0], seeds...)
		for _, seed := range seeds {
			previous[seed], distance[seed] = -2, 0
		}
		// Breadth-first order gives each module its shortest chain; visited modules end cycles.
		for next := 0; next < len(seen); next++ {
			current := seen[next]
			for _, dependent := range index.dependents[current] {
				if previous[dependent] != -1 {
					continue
				}
				previous[dependent], distance[dependent] = current, distance[current]+1
				seen = append(seen, dependent)
			}
		}
		state := &fileReach{modules: slices.Clone(seen)}
		slices.Sort(state.modules)
		state.previous = make([]int32, len(state.modules))
		state.distance = make([]int32, len(state.modules))
		for i, module := range state.modules {
			state.previous[i], state.distance[i] = previous[module], distance[module]
			previous[module] = -1
		}
		traversals[key] = state
		reach.reached[file] = state
	}
	return reach
}

// best returns the shortest explanation from a changed file to any of the anchors, or nil.
func (reach *impactReach) best(anchors ...string) []string {
	if reach == nil {
		return nil
	}
	var result []string
	for _, anchor := range anchors {
		if anchor == "" {
			continue
		}
		candidate, ok := reach.anchors[anchor]
		if !ok {
			candidate = reach.resolve(anchor)
			reach.anchors[anchor] = candidate
		}
		result = shorterPath(result, candidate)
	}
	return result
}

func (reach *impactReach) resolve(anchor string) []string {
	var result []string
	modules := reach.index.containing(anchor)
	if len(modules) == 0 {
		return nil
	}
	for _, file := range reach.files {
		state := reach.reached[file]
		if file == anchor || state == nil {
			continue
		}
		for _, module := range modules {
			_, distance, ok := state.lookup(module)
			if !ok {
				continue
			}
			reach.linked[file] = true
			// The explanation holds the changed file, distance+1 modules and the anchor.
			if result != nil && int(distance)+3 > len(result) {
				continue
			}
			chain := make([]string, 0, distance+1)
			for current := module; current >= 0; {
				chain = append(chain, reach.index.names[current])
				current, _, _ = state.lookup(current)
			}
			slices.Reverse(chain)
			candidate := append(append([]string{file}, chain...), anchor)
			result = shorterPath(result, candidate)
		}
	}
	return result
}

// shorterPath prefers the shorter explanation and breaks ties by its text.
func shorterPath(current, candidate []string) []string {
	switch {
	case candidate == nil:
		return current
	case current == nil, len(candidate) < len(current):
		return candidate
	case len(candidate) == len(current) && strings.Join(candidate, "\x00") < strings.Join(current, "\x00"):
		return candidate
	}
	return current
}

func (reach *impactReach) unknownReason(file string) string {
	if !reach.covered[file] {
		return UnknownNotInGraph
	}
	if !reach.linked[file] {
		return UnknownNoLinkedDependents
	}
	return ""
}

func requirementAnchors(item RequirementDetails) []string {
	anchors := append([]string{item.Source}, item.Files...)
	anchors = append(anchors, taskAnchors(item.Tasks)...)
	for _, link := range item.Tests {
		anchors = append(anchors, testAnchors(link)...)
	}
	return anchors
}

func criterionAnchors(criterion CriterionDetails) []string {
	anchors := slices.Clone(criterion.Files)
	anchors = append(anchors, taskAnchors(criterion.Tasks)...)
	return append(anchors, criterion.ManualSources...)
}

func testAnchors(link TestLink) []string {
	return []string{link.Source, selectorFile(link.Selector)}
}

func taskAnchors(tasks []TaskLink) []string {
	var anchors []string
	for _, task := range tasks {
		anchors = append(anchors, task.Source, task.DeclaredIn)
		anchors = append(anchors, task.Files...)
		anchors = append(anchors, task.LinkedFrom...)
	}
	return anchors
}
