## Context

Impact today is computed by `markRequirementImpact`, `markCriterionImpact` and `markTestImpact` in `revision_diff.go`: a changed path is affected only if it is literally one of the paths linked to a requirement, criterion, task or test. `AffectedRequirements` (MCP) reuses the same functions. Unlinked changed files are reported as `unknown_impact`.

## Decisions

### Graph file

`veritrellis.toml`:

```toml
[impact]
graph = "dependencies.json"
```

The file is project-relative, a regular file (no symlink) and tracked by Git. Format, version 1:

```json
{
  "version": 1,
  "modules": {
    "money":    { "paths": ["src/money.mjs"] },
    "pricing":  { "paths": ["src/pricing/*.mjs"], "depends_on": ["money"] },
    "checkout": { "paths": ["src/checkout.mjs", "test/checkout.test.mjs"], "depends_on": ["pricing"] }
  }
}
```

- A module groups paths and declares the modules it depends on. A file-level graph uses one module per file. Grouping keeps generated graphs small and matches what `go list`, madge or pydeps emit.
- Paths use the same pattern rules as `paths.specifications` (project-relative, one `path.Match` per segment, `**` for any depth).
- Validation fails `vt diff`, `vt verify --changed` and MCP (no silent fallback): unknown version, a `depends_on` naming a missing module, absolute or `..` paths, invalid patterns, more than 20 000 modules or a file over 10 MB (checked with `git cat-file -s` before reading). `vt report`, and so gates and badges, record the problem in `impact_issue` and keep explicit impact, because they do not use inferred candidates.
- Docs show short generators for Go (`go list -deps -json`) and JavaScript (madge `--json`); generators are not part of vt.

### Versioning

The graph is read from Git at both revisions (`git show <rev>:<graph>`), not from the worktree. Traversal uses the **union** of the base and head graphs so that a removed dependency still propagates a change that existed at the base. If the file is missing at the head, the command fails; if it is missing only at the base, the head graph is used and the output says so.

### Traversal

1. Seeds: each changed path, matched against module paths. A deleted file is matched against the base graph.
2. Breadth-first search over reverse `depends_on` edges with a visited set, so cycles end. The first visit records the predecessor, giving a shortest path; ties break by module name for deterministic output.
3. Reached files: the explicit anchors already used today (spec source, requirement and criterion files, task files, pytest test files) that match a reached module's paths.
4. A criterion with a reached anchor and no explicit impact becomes inferred. Each criterion appears once, with the shortest path among all seeds (ties: changed path, then module order).

Example explanation, as printed: `src/money.mjs (money) used by cart, used by checkout (src/checkout.mjs)`. JSON keeps the list `[changed file, modules…, linked file]`. A linked file in the same module as the changed file is reached too (`same module as`).

### Unknown impact

A changed file stays in `unknown_impact` unless it is explicitly linked or leads to at least one inferred criterion. JSON gains `unknown_reasons`: `not_in_graph` (no module covers it) or `no_linked_dependents` (covered, but no dependent is linked). The text output keeps "Unknown impact" lines and adds the reason.

### Output

- `RevisionDiff` and `PathImpact` gain `inferred: [{requirement, criterion, origin, path: [...]}]`. `potentially_affected` keeps only explicit requirements so existing consumers keep their meaning.
- `ComparedCheck` gains `impact: "explicit" | "inferred"` and `impact_path` when inferred.
- `vt verify --changed` preview prints `Selected: … (inferred via …)` and a summary `Selected 3 of 7 runnable checks: 1 explicit, 2 inferred; 1 file with unknown impact.` The approval digest covers the selected plans and both revisions; the graph is read from Git at those revisions, so it is bound too. `ComparedCheck.impact` and the preview `impact` fields are only written when a graph is configured.
- `--explicit-only` (only with `--changed`) skips inferred plans but still lists them.

### Why inferred checks are selected by default

The roadmap asks to compare the selection with a full run. Leaving inferred checks out would keep the subset narrower than the evidence suggests; the preview and approval already make every selected command visible.

## Risks

- A stale or incomplete graph under-reports. Mitigation: graph-less files stay unknown, the summary shows the subset size, and `--all` is never narrowed.
- Broad modules over-select. This is safe and visible in the preview.
- Large graphs: traversal is linear in modules plus edges; limits above bound memory.

## Outside this change

Generating graphs inside vt, language-specific parsers, symbol-level impact, weighting or ranking candidates, using the graph in `vt gate` or badges, and claiming that unlinked requirements are unaffected.
