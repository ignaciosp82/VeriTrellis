## Why

Four published-release and CI behaviors require real provider evidence. The single-commit verification snapshot has no comparison base.

## What Changes

Validate scoped pilot receipts and verify the parent snapshot before the proposed one.

## Capabilities

### Modified Capabilities

- ci-self-verification: compare real source snapshots and validate external pilot evidence.

## Impact

CI fetches a parent, runs two plans and reports the scope of external evidence.
