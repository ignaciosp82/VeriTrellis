## Why

A check that passes and fails on the same commit, under the same command and environment, is unreliable evidence: its latest attempt decides the requirement state, so a requirement can flip between verified and failed without any code change. `vt history <id>` already records every attempt, but finding mixed sequences means reading each requirement by hand. Issue #55 (DESIGN 13.13, milestone v0.8.0) asks to group comparable attempts, flag mixed results after a configurable sample minimum and link the observations behind each flag.

## What Changes

- `vt history --flaky [--all] [--format text|json]` groups recorded attempts by check (criterion, profile and selector), revision and execution context, and classifies each group as `FLAKY`, `UNCONFIRMED`, `NO_OUTCOME` or `CONSISTENT`, with the evidence IDs behind it.
- New setting `quality.minimum_attempts` (2 to 1000, default 5): passing or failing attempts a mixed group needs to be `FLAKY`.
- Timeouts and execution errors are counted apart and never count as failures.
- New read-only MCP tool `get_flaky_checks` with the same JSON.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- evidence: detect unreliable checks (EVD-010).
- local-mcp: expose flaky checks (MCP-005).

## Impact

`internal/project` (new analysis, configuration), `cmd/vt history`, `internal/localmcp`, documentation (CLI, configuration, architecture, README, DESIGN 10.12 and 13.13, agent skill, site EN/ES). No schema change, no change to status, gates, badges or bundles.
