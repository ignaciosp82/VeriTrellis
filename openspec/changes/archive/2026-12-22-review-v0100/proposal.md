## Why

The review of main before v0.10.0 found that 50 waiting agent requests also blocked a person's own decisions in `vt suggest`, and that text from a mutation report could carry terminal control characters.

## What Changes

- The limit of waiting requests applies to agents only.
- vt drops control characters from mutation report text and MCP client names before it stores them.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- test-suggestions: decisions do not depend on waiting agent requests (SUG-001-02).

## Impact

`internal/project`. No interface or database change.
