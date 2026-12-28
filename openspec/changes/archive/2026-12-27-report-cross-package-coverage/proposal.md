## Why

Issue #202 needs comparable statement coverage from base and head. A lower percentage can reflect additional measured statements, fewer covered statements, or both.

## What Changes

Run isolated read-only pull request jobs, publish profiles and report advisory deltas with explicit handling of missing or incompatible data. Add controlled fixtures and document the threshold policy.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. CI reports do not affect vt gates or requirement evidence.

## Impact

GitHub Actions runtime and artifacts, a Python standard-library comparison helper, tests and developer documentation.
