# Proposal

## Why

[Issue #142](https://github.com/ignaciosp82/VeriTrellis/issues/142). Reusable groups and shared launches reached `vt verify` first. Agent requests rejected a reusable group as `profile`, ran grouped checks one by one and explained an ambiguous selector only after a failed request.

## What Changes

- Add `preview_verification`, a read-only tool of the verification permission, with resolved checks, groups, exclusions and ambiguity.
- Accept a reusable group as `profile` and an `isolated` option in requests.
- Group compatible Go checks of a request and bind the approval to the groups.
- Keep every recorded result of a shared launch in the request, also when it is interrupted.
- Warn the reviewer when a proposed link would be ambiguous.
- Update the skill and exercise it as Codex, Claude Code and OpenCode.

## Capabilities

### New Capabilities

### Modified Capabilities

- `local-mcp` adds resolved previews and grouped requests.
- `agent-integration` adds guidance for them.

## Impact

MCP request tools, `vt requests`, the installed skill, tests and docs. The database schema and the CLI flags do not change.
