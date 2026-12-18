## Why

`vt diff`, `vt verify --changed` and the MCP tool `get_affected_requirements` only find requirements whose explicit links (spec source, criterion and task files, test files) include a changed path. A change to a shared helper that is not linked to any criterion appears as unknown impact, even when linked code depends on it. Reviewers must then guess or run everything (ROADMAP 13.8).

## What Changes

- New optional setting `impact.graph`: a project-relative JSON dependency graph committed with the code. Projects generate it with their own tools (`go list`, madge, pydeps, a script); VeriTrellis only reads it.
- Changed paths are traced through reverse dependencies of the graph. Every criterion whose explicit links reach a dependent file becomes an **inferred** candidate, listed once with the shortest dependency path and the changed file it comes from. Explicit candidates stay explicit and keep priority.
- Cycles are traversed once. Changed files that the graph does not describe stay in unknown impact with the reason `not_in_graph`; files whose dependents reach no linked requirement stay unknown with `no_linked_dependents`. Nothing is claimed unaffected.
- `vt verify --changed` selects explicit and inferred checks in one approved batch, marks each origin in the preview, and prints how many of all runnable checks were selected so the subset can be compared with `vt verify --all`. `--explicit-only` keeps today's behaviour.
- `vt diff`, the JSON preview, `vt report` and `get_affected_requirements` gain the inferred list with its paths.
- Without `impact.graph` every command behaves exactly as today.

## Capabilities

### Modified Capabilities

- revision-comparison: infer affected checks through a declared dependency graph.
- local-mcp: report inferred impact with its explanation.

## Impact

`internal/project` (new `impact_graph.go`, `revision_diff.go`, `path_impact.go`, configuration), `cmd/vt` (diff, verify, Markdown and HTML report), MCP output, docs (CLI pages, configuration, README, ROADMAP 13.8, site EN/ES), a new `examples/impact-graph` fixture and self-verification mappings. No database schema change.
