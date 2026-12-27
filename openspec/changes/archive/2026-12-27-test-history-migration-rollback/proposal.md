## Why

Issue #205 needs a regression matrix for #153 and #154 covering historical evidence and recovery after partial migration.

## What Changes

Exercise disposable databases for each supported layout. Force a late DDL failure, check rollback, retry and repeat. Verify future versions are refused unchanged.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. Tests cover the existing SQLite migration contract.

## Impact

Only internal/project tests. No changes to the runtime, schema or dependencies.
