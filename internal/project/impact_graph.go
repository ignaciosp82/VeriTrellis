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
	if decoder.More() {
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

func (graph impactGraph) containing(file string) []string {
	segments := strings.Split(file, "/")
	var names []string
	for _, name := range slices.Sorted(maps.Keys(graph.modules)) {
		for _, glob := range graph.globs[name] {
			if matchesSpecPath(glob, segments, false) {
				names = append(names, name)
				break
			}
		}
	}
	return names
}

// readImpactGraph loads the configured graph from the given revisions and merges them.
// It fails when the graph is missing at the first revision and reports which revisions supplied it.
func readImpactGraph(ctx context.Context, root, graphPath string, revisions ...string) (impactGraph, []string, error) {
	var merged impactGraph
	var used []string
	for i, revision := range revisions {
		data, err := readGitBlob(ctx, root, revision+":"+graphPath, maxGraphBytes)
		if errors.Is(err, errBlobTooLarge) {
			return impactGraph{}, nil, fmt.Errorf("impact.graph %q at %s exceeds %d bytes", graphPath, shortRevision(revision), maxGraphBytes)
		}
		if err != nil {
			if i == 0 {
				return impactGraph{}, nil, fmt.Errorf("impact.graph %q is not committed at %s", graphPath, shortRevision(revision))
			}
			continue
		}
		graph, err := parseImpactGraph(data)
		if err != nil {
			return impactGraph{}, nil, fmt.Errorf("impact.graph %q at %s: %w", graphPath, shortRevision(revision), err)
		}
		if merged.modules == nil {
			merged = graph
		} else {
			merged.merge(graph)
		}
		used = append(used, revision)
	}
	return merged, used, nil
}

var errBlobTooLarge = errors.New("blob too large")

// readGitBlob reads a committed regular file without loading more than limit bytes.
func readGitBlob(ctx context.Context, root, object string, limit int64) ([]byte, error) {
	git := func(args ...string) *exec.Cmd {
		cmd := exec.CommandContext(ctx, "git", args...)
		cmd.Dir, cmd.Env = root, gitReadEnvironment()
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

// impactReach records, for each changed file, the modules reached through reverse dependencies.
type impactReach struct {
	graph   impactGraph
	files   []string
	covered map[string]bool
	reached map[string]map[string]string // file -> reached module -> predecessor ("" for a seed)
	linked  map[string]bool              // file -> reaches an explicit anchor
	anchors map[string][]string
}

func newImpactReach(graph impactGraph, files []string) *impactReach {
	dependents := make(map[string][]string)
	for _, name := range slices.Sorted(maps.Keys(graph.modules)) {
		for _, dependency := range graph.modules[name].DependsOn {
			dependents[dependency] = append(dependents[dependency], name)
		}
	}
	reach := &impactReach{graph: graph, files: files, covered: map[string]bool{},
		reached: map[string]map[string]string{}, linked: map[string]bool{}, anchors: map[string][]string{}}
	for _, file := range files {
		seeds := graph.containing(file)
		reach.covered[file] = len(seeds) != 0
		previous := make(map[string]string)
		queue := slices.Clone(seeds)
		for _, seed := range seeds {
			previous[seed] = ""
		}
		// Breadth-first order gives each module its shortest chain; the visited map ends cycles.
		for len(queue) != 0 {
			current := queue[0]
			queue = queue[1:]
			for _, next := range dependents[current] {
				if _, seen := previous[next]; seen {
					continue
				}
				previous[next] = current
				queue = append(queue, next)
			}
		}
		reach.reached[file] = previous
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
	modules := reach.graph.containing(anchor)
	for _, file := range reach.files {
		if file == anchor {
			continue
		}
		previous := reach.reached[file]
		for _, module := range modules {
			if _, ok := previous[module]; !ok {
				continue
			}
			reach.linked[file] = true
			var chain []string
			for current := module; current != ""; current = previous[current] {
				chain = append(chain, current)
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
