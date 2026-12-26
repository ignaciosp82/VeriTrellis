## Why

The planned SQLite migration and the first trust policy have different failure modes. Separating them lets users validate local history before any exchange between workspaces.

## What Changes

- Map verification and read paths for #209 and define a first regression test.
- Sequence the history and quality issues across three milestones. Move provisional targets one release later.

## Capabilities

### New Capabilities

None. This change records planning decisions only.

### Modified Capabilities

None. Each behavior change requires its own OpenSpec proposal and verification.

## Impact

Updates GitHub milestones, ROADMAP.md and DESIGN.md. No changes to the database, CLI, MCP, dependencies or normative specifications.
