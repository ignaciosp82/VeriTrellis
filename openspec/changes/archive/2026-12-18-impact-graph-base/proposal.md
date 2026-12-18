## Why

The second review of main for v0.5.0 found that a dependency graph committed in an invalid state blocks the commit that repairs it (issue #73). `vt diff` and `vt verify --changed` merge the graphs of the base and head revisions and failed when either was invalid, so after a broken graph landed, the next commit could not be compared with its parent even when it fixed the graph. `vt verify --changed --explicit-only`, which does not use inferred candidates, failed the same way.

## What Changes

- A graph that is invalid or too large only at the base revision is ignored with a warning (`impact_warnings` in JSON, `Dependency graph warning:` in text and Markdown reports). The head graph must still be valid.
- `vt verify --changed --explicit-only` records a graph problem as `Dependency graph not used` instead of failing.

## Capabilities

### Modified Capabilities

- revision-comparison: new scenarios REG-003-06 and REG-003-07.

## Impact

`internal/project/impact_graph.go`, `internal/project/revision_diff.go`, `internal/project/path_impact.go`, `cmd/vt/diff.go`, `cmd/vt/report.go`, `cmd/vt/impact_test.go`, docs (`configuration.md`, `cli/diff.md`, `cli/verify.md`), `specs/test-mappings.yaml`. No schema or approval digest change.
