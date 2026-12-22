## Why

The review of main before v0.10.0 found that 50 waiting agent requests also blocked a person's own decisions in `vt suggest`, that text from a mutation report could carry terminal control characters, that the test inventory misread some Python files, and that a malformed mapping file could crash a mapping proposal.

## What Changes

- The limit of waiting requests applies to agents only.
- vt drops control characters from mutation report text and MCP client names before it stores them, and from the file names and imported reports that it prints.
- The inventory of Python tests follows indentation, strings and brackets. It finds methods after a multi-line string or a helper, tests in nested and `unittest.TestCase` classes and tests under a condition. It no longer lists functions inside strings or other functions.
- vt refuses to edit a mapping file whose positions it cannot resolve.
- `vt suggest` says when the only matches of a criterion were dismissed.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- test-suggestions: decisions do not depend on waiting agent requests (SUG-001-02), and the names of Python tests match pytest collection (SUG-001-05).

## Impact

`internal/project`. No interface or database change.
