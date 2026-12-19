## Why

On this repository `get_project_status` returns about 43 KB for 66 requirements, and `list_requirements` without a filter repeats the same data (issue #42, DESIGN 13.15). Agents spend much of their context window on criteria they do not need, and only `get_latest_evidence` can be bounded today.

## What Changes

- `get_project_status` and `list_requirements` accept `summary`, which returns counts and requirement states without criteria, files or tasks.
- `list_requirements` is paginated: `limit` from 1 to 200 (50 by default), `total`, and an opaque `next_cursor` bound to the revision, the state filter and the last requirement returned.
- Without `summary`, `get_project_status` still returns the full status, so existing clients keep working.

## Capabilities

### Modified Capabilities

- local-mcp: new requirement MCP-004 with scenarios MCP-004-01 and MCP-004-02.

## Impact

`internal/localmcp/server.go`, new `internal/localmcp/pages.go`, `cmd/vt/mcp_test.go`, `docs/cli/mcp.md`, `docs/architecture.md`, the agent skill's MCP reference, `DESIGN.md`, `specs/test-mappings.yaml` and `specs/verification.toml`. No CLI, database or approval change. `list_requirements` callers that relied on one unbounded response now receive the first 50 requirements with a `next_cursor`.
