package project

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestImpactGraphTraversal(t *testing.T) {
	for _, tc := range []struct{ name, graph, message string }{
		{"version", `{"modules": {}}`, "version 1"},
		{"future version", `{"version": 2, "modules": {}}`, "version 1"},
		{"missing module", `{"version": 1, "modules": {"a": {"paths": ["a.go"], "depends_on": ["b"]}}}`, `missing module "b"`},
		{"outside path", `{"version": 1, "modules": {"a": {"paths": ["../a.go"]}}}`, "project-relative"},
		{"absolute path", `{"version": 1, "modules": {"a": {"paths": ["/a.go"]}}}`, "project-relative"},
		{"no paths", `{"version": 1, "modules": {"a": {}}}`, "no paths"},
		{"bad pattern", `{"version": 1, "modules": {"a": {"paths": ["src/[a"]}}}`, "invalid pattern"},
		{"unknown field", `{"version": 1, "modules": {}, "edges": []}`, "unknown field"},
		{"trailing data", `{"version": 1, "modules": {}} {}`, "one JSON object"},
		{"extra bracket", `{"version": 1, "modules": {}}}`, "one JSON object"},
	} {
		if _, err := parseImpactGraph([]byte(tc.graph)); err == nil || !strings.Contains(err.Error(), tc.message) {
			t.Errorf("%s: expected %q, got %v", tc.name, tc.message, err)
		}
	}

	head, err := parseImpactGraph([]byte(`{"version": 1, "modules": {
		"money": {"paths": ["src/money/**"]},
		"cart": {"paths": ["src/cart.go"], "depends_on": ["money", "checkout"]},
		"checkout": {"paths": ["src/checkout.go"], "depends_on": ["cart"]},
		"report": {"paths": ["src/report.go"], "depends_on": ["checkout", "money"]},
		"log": {"paths": ["src/log.go"], "depends_on": ["money"]},
		"shared": {"paths": ["**/shared/*.go", "lib/util.go"]},
		"api": {"paths": ["api/*.go"], "depends_on": ["shared"]}
	}}`))
	if err != nil {
		t.Fatal(err)
	}
	base, err := parseImpactGraph([]byte(`{"version": 1, "modules": {
		"money": {"paths": ["src/money/**"]},
		"legacy": {"paths": ["src/legacy.go"], "depends_on": ["money"]}
	}}`))
	if err != nil {
		t.Fatal(err)
	}
	head.merge(base)

	reach := newImpactReach(head, []string{"src/money/round.go", "notes.txt", "src/log.go", "deep/x/shared/a.go", "lib/util.go"})
	// Patterns starting with a wildcard, literal paths and directory patterns are all matched.
	if got := reach.best("api/handler.go"); !slices.Equal(got, []string{"deep/x/shared/a.go", "shared", "api", "api/handler.go"}) {
		t.Fatalf("unexpected path from a leading wildcard: %v", got)
	}
	if reach.unknownReason("lib/util.go") != "" {
		t.Fatal("a literal module path was not matched")
	}
	// The cart/checkout cycle ends and the shortest path wins over the longer one through the cycle.
	if got := reach.best("src/report.go"); !slices.Equal(got, []string{"src/money/round.go", "money", "report", "src/report.go"}) {
		t.Fatalf("unexpected shortest path: %v", got)
	}
	if got := reach.best("src/checkout.go"); !slices.Equal(got, []string{"src/money/round.go", "money", "cart", "checkout", "src/checkout.go"}) {
		t.Fatalf("unexpected path through the cycle: %v", got)
	}
	// An edge present only at the base still propagates.
	if got := reach.best("src/legacy.go"); len(got) != 4 || got[2] != "legacy" {
		t.Fatalf("base-only dependency was not traversed: %v", got)
	}
	// Among anchors, the shorter explanation is returned.
	if got := reach.best("src/checkout.go", "src/cart.go"); !slices.Equal(got, []string{"src/money/round.go", "money", "cart", "src/cart.go"}) {
		t.Fatalf("unexpected best anchor: %v", got)
	}
	if got := reach.best("unrelated.go", ""); got != nil {
		t.Fatalf("unrelated anchor reached: %v", got)
	}
	if reason := reach.unknownReason("notes.txt"); reason != UnknownNotInGraph {
		t.Fatalf("file outside the graph: %q", reason)
	}
	if reason := reach.unknownReason("src/log.go"); reason != UnknownNoLinkedDependents {
		t.Fatalf("file without linked dependents: %q", reason)
	}
	if reason := reach.unknownReason("src/money/round.go"); reason != "" {
		t.Fatalf("linked file reported unknown: %q", reason)
	}
	// Route folders such as [id] are real names, alone or below a wildcard.
	routes, err := parseImpactGraph([]byte(`{"version": 1, "modules": {
		"page": {"paths": ["app/[id]/page.tsx"], "depends_on": ["slug"]},
		"slug": {"paths": ["app/[...slug]/**"]}
	}}`))
	if err != nil {
		t.Fatal(err)
	}
	reach = newImpactReach(routes, []string{"app/[...slug]/lib/data.ts"})
	if got := reach.best("app/[id]/page.tsx"); !slices.Equal(got, []string{"app/[...slug]/lib/data.ts", "slug", "page", "app/[id]/page.tsx"}) {
		t.Fatalf("unexpected path between bracketed folders: %v", got)
	}
	for _, valid := range []string{"", "dependencies.json", "graphs/deps.json"} {
		if err := validateImpactSetting(valid); err != nil {
			t.Fatalf("%q: %v", valid, err)
		}
	}
	for _, invalid := range []string{"../deps.json", "/deps.json", "./deps.json", `graphs\deps.json`} {
		if err := validateImpactSetting(invalid); err == nil {
			t.Fatalf("%q accepted", invalid)
		}
	}
}

func TestReadGitBlobLimit(t *testing.T) {
	root := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if data, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, data)
		}
	}
	git("init", "--quiet")
	if err := os.MkdirAll(filepath.Join(root, "dir"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "dir", "graph.json"), []byte("0123456789"), 0o600); err != nil {
		t.Fatal(err)
	}
	git("add", "dir")
	git("-c", "user.name=VeriTrellis", "-c", "user.email=vt@example.test", "-c", "commit.gpgsign=false", "commit", "-qm", "graph")
	ctx := context.Background()
	if data, err := readGitBlob(ctx, root, "HEAD:dir/graph.json", 10); err != nil || string(data) != "0123456789" {
		t.Fatalf("read within the limit: %q %v", data, err)
	}
	if _, err := readGitBlob(ctx, root, "HEAD:dir/graph.json", 9); !errors.Is(err, errBlobTooLarge) {
		t.Fatalf("oversized blob accepted: %v", err)
	}
	if _, err := readGitBlob(ctx, root, "HEAD:dir", 100); err == nil {
		t.Fatal("a directory was read as a graph")
	}
	if _, err := readGitBlob(ctx, root, "HEAD:missing.json", 100); err == nil {
		t.Fatal("a missing graph was read")
	}
}
