## Why

The CLI records evidence per criterion. Users need a project summary that
distinguishes evidence applicable to the current context from history.

## What Changes

- Evaluate criterion and requirement status from current evidence.
- Expose the same status model as text and JSON with `vt status`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `evidence`: evaluate current mapped checks and summarize conformity.

## Impact

Read-only CLI, evidence and configuration queries, and tests for revision,
policy and result changes. Manual reviews and implementation metadata remain
outside this change.
