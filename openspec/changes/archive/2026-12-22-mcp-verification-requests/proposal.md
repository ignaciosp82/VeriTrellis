## Why

Agents connected through MCP can read verification state but cannot ask for a check to run. Issue #53 (DESIGN 13.9, milestone v0.10.0) asks for reviewed requests whose approval is bound to the exact operation.

## What Changes

- The opt-in setting `mcp.allow_verification_requests` adds the MCP tools `request_verification` and `get_request`.
- The new command `vt requests` lists, reviews, approves and rejects requests.
- Database schema 12 stores requests and their outcome.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- local-mcp: verification requests with approval in the CLI (MCP-006).

## Impact

`internal/project`, `internal/localmcp`, `cmd/vt`, the agent skill, documentation. Default sessions keep the same tools. Older releases refuse a database upgraded to schema 12.
