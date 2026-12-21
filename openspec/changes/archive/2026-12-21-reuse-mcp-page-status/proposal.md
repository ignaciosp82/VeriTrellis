## Why

Issue #97 (PERF-03): every `list_requirements` call evaluated the whole project status before cutting out one page. Following `next_cursor` through N requirements at `limit` per page therefore evaluated the project N/limit times. With 1,000 requirements and 5,000 checks, reading all 20 pages of 50 took 9.0 s, about 450 ms per page.

## What Changes

- The MCP server keeps the status evaluated for a first page as a snapshot and names it in the cursor. A later page reuses the snapshot only while a token of everything status reads is unchanged: the clean Git revision, `veritrellis.toml`, the mapping files, the imported requirements and criteria, the amount of automated and manual evidence, the resolved profile executables and the verification environment.
- Any change to those inputs, an evicted or expired snapshot (at most 4, 15 minutes) or a dirty worktree falls back to evaluating status for the page, exactly as before. The cursor checks for revision, filter and earlier pages are unchanged and still apply to reused snapshots.
- Cursors issued before this change remain valid.

## Capabilities

### Modified Capabilities

- local-mcp: new scenario MCP-004-03.

## Impact

`internal/project/status_token.go`, `internal/localmcp/snapshots.go`, `internal/localmcp/pages.go`, `internal/localmcp/server.go`, tests, `docs/cli/mcp.md`, `specs/test-mappings.yaml`, `specs/verification.toml`. No CLI, schema or result format change; `list_requirements` returns the same fields.
