## Why

#155 needs smaller offline histories and fewer SQLite calls while retaining independent attempts, errors and durations.

## What Changes

Encode eligible local facts in versioned, independently bounded blocks. Batch facts and assignments in the existing transaction. Compare encoding costs including Zstandard and test failure handling.

## Capabilities

### Modified Capabilities

- evidence: Preserve every invocation through block compression and grouped database writes.

## Impact

Advance SQLite to schema 15 on write. Preserve earlier JSON and the existing indexes, CLI, MCP, transport and evidence projection.
