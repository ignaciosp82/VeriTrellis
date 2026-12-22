## Why

A second review before v0.10.0 found that an approved request could stay `STARTED` forever. A verification holds the project database while its command runs. If another one took the database just before the request ended, vt could not record the outcome and the agent never saw it, although the evidence was stored.

## What Changes

- vt waits for the database to record the outcome of an approved request.
- A command that finds the database in use says so instead of `database is locked (5) (SQLITE_BUSY)`.
- Mapping proposals and suggestions also work when a multi-line flow list precedes the new link.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- local-mcp: the outcome of a request survives a busy database (MCP-006-05).

## Impact

`internal/project`. No interface or database change.
