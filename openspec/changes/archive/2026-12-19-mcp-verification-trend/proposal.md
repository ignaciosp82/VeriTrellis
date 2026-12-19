## Why

`vt history --trend` shows how verification evolved over recent commits, but the read-only MCP server has no equivalent. Agents must shell out and parse CLI output to see regressions, recoveries and gaps across revisions (issue #43, ROADMAP 13.6).

## What Changes

Add a read-only `get_verification_trend` MCP tool. It returns the same JSON as `vt history --trend --format json`: per-revision counts, scope changes, gaps, regressions, recoveries and the deciding evidence IDs. An optional `limit` selects 1 to 100 first-parent revisions (default 10), so responses stay bounded.

## Capabilities

### Modified Capabilities

- local-mcp: expose the verification trend.

## Impact

`internal/localmcp`, MCP and history documentation, README, architecture guide, agent skill MCP reference, DESIGN.md (10.11, 13.6), site (EN and ES) and self-verification mappings. No schema change.
