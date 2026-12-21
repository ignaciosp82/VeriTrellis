## Why

Issue #98 (PERF-04): `vt history --flaky` built every attempt of every group before deciding which groups to list. Default output lists only flagged groups and groups with execution errors, so on a healthy history almost everything built was thrown away. `get_flaky_checks` returned the whole listing in one MCP response, however large.

## What Changes

- Without `--all`, vt counts every group in SQL (attempts, passes, failures, timeouts, errors and the first attempt's time and ID), assigns statuses, and then reads attempts only for the listed groups, in batches of criteria through the schema 10 evidence index.
- `--all` keeps the previous single ordered pass, which reads counts and attempts together, because it lists every group.
- `get_flaky_checks` takes optional `limit` (1 to 500, default 100) and `cursor`, returns `total` and `next_cursor`, and keeps every evidence ID of each listed check. A cursor is rejected when the checks before it changed. With up to 100 listed checks the result equals the CLI JSON, plus `total`.

## Capabilities

### Modified Capabilities

- evidence: new scenario EVD-010-05.
- local-mcp: MCP-005 pages listed checks; new scenario MCP-005-02.

## Impact

`internal/project/flaky.go`, `internal/localmcp/flaky.go`, `internal/localmcp/server.go`, tests, `docs/cli/history.md`, `docs/cli/mcp.md`, `specs/test-mappings.yaml`, `specs/verification.toml`. No schema or CLI JSON change.
