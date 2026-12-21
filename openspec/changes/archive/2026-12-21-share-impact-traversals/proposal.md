## Why

Issue #96 (PERF-02): impact tracing kept two `int32` arrays the size of the whole module index for every changed file. With 5,000 changed files and 20,000 modules that is about 800 MB for the arrays alone, even when the files sit in the same module and their traversals are identical.

## What Changes

- Files whose paths fall in the same set of modules share one breadth-first traversal.
- Each traversal keeps only the modules it reached, sorted, with their predecessor and distance, instead of full-size arrays. One full-size working pair is reused for every traversal.
- Shortest explanations, their tie-breaking, cycles, unknown impact reasons and the base/head graph merge are unchanged: every predecessor and distance equals that of the previous per-file traversal.

## Capabilities

### Modified Capabilities

- revision-comparison: new scenario REG-003-08.

## Impact

`internal/project/impact_graph.go`, new `internal/project/impact_reach_test.go`, `specs/test-mappings.yaml`, `specs/verification.toml`. No CLI, JSON, MCP or schema change.
