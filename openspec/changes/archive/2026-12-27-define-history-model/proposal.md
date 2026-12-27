## Why

#146 requires a model that separates selected checks from observed outcomes before SQLite changes.

## What Changes

Define a project-local record graph and exercise partial attempts and retirement independently of storage.

## Capabilities

### Modified Capabilities

- evidence: Preserve relationships across scope changes and interrupted runs.

## Impact

Internal domain types, documentation and tests. Existing storage and external formats remain unchanged.
