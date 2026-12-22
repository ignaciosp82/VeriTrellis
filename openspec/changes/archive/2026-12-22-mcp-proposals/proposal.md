## Why

Agents often know which test covers a criterion or what a manual review should say, but MCP gives them no reviewed way to hand it over. Issue #64 (DESIGN 13.9, milestone v0.10.0) asks for separate permissions and specifications for both.

## What Changes

- `mcp.allow_mapping_proposals` adds the MCP tool `propose_mapping`.
- `mcp.allow_manual_evidence_proposals` adds the MCP tool `propose_manual_evidence`.
- `vt requests` shows, applies and rejects both, with `--author` to confirm a manual review.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- local-mcp: mapping proposals (MCP-007) and drafted manual reviews (MCP-008).

## Impact

`internal/project`, `internal/localmcp`, `cmd/vt`, the agent skill, documentation. Default sessions and the database schema do not change.
