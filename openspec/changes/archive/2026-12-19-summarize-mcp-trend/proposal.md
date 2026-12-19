## Why

The v0.6.0 pre-release review measured `get_verification_trend` on a project with 120 requirements: about 104 KB of JSON at the default limit of 10 revisions and about 1 MB at the maximum of 100, before the text copy of the same JSON. Each revision lists every requirement in scope, even revisions without evidence. That is larger than the 43 KB status response that motivated bounded MCP responses (issue #42), so the trend tool needs the same summary mode.

## What Changes

Add an optional `summary` to `get_verification_trend`. It keeps the header and, for every revision, the counts, gap flag, scope changes, regressions and recoveries, and leaves out the per-requirement states and evidence IDs. On the same project the default call drops to about 3 KB and 100 revisions to about 29 KB. Without `summary` the result is unchanged and still equals `vt history --trend --format json`.

## Capabilities

### Modified Capabilities

- local-mcp: summarize the verification trend.

## Impact

`internal/localmcp`, the MCP and architecture documentation, the agent skill MCP reference and DESIGN.md (10.11, 13.15). No CLI or schema change.
