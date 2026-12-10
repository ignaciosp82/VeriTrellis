## Why

Codex and OpenCode need structured access to verification data from a local VeriTrellis project.

## What Changes

- Serve project-scoped MCP tools over stdio on the existing vt executable.
- Expose status, requirements, coverage, failures, evidence and path impact.

## Capabilities

### New Capabilities

- `local-mcp`: read-only tools for agents.

## Impact

CLI, verification queries, the Go module and agent configuration documentation.
