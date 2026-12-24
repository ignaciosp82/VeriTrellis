# Proposal

## Why

OpenSpec headings usually have no ID. The only way to map them was `local:<number>`, the row of one database. A requirement added above the others shifts those numbers in every new database, so CI could mark a requirement as verified with the tests of another one.

vt also failed in ordinary setups: files ignored by the user's own Git settings, CI containers where another user owns the checkout, unreadable directories during `vt init`, a database after a power cut, and configurations saved with a byte order mark.

## What Changes

- **BREAKING**: mapping files name items without an ID by source file and heading, such as `openspec/specs/auth/spec.md#Login`, and scenarios by heading. `local:` numbers are rejected.
- vt respects the user's Git settings for ignored files, line endings and trusted directories.
- Errors about the worktree name the files, and errors about a missing base mention shallow clones.
- Initialization and database reads work in the setups above.

## Capabilities

### New Capabilities

### Modified Capabilities

- `traceability` maps items without an ID.
- `project-initialization` accepts more directories and configurations.
- `evidence` agrees with the user's Git status and recovers interrupted writes.
- `revision-comparison` explains shallow clones.

## Impact

Projects that map `local:` numbers must replace them once. `vt requirement <id>` shows the ID to use. The database schema stays the same.
