## Why

Pytest checks need case-level evidence. A successful process alone does not
show that the mapped node ran and passed.

## What Changes

- Add a pytest result format for authorized local verification profiles.
- Select and account for one exact test node, including parameterized nodes.
- Normalize test failures, skips, runner errors and timeouts.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `safe-execution`: require structured results for the selected pytest case.

## Impact

Verification plans, result normalization, documentation and tests. The project
provides its own Python interpreter with pytest installed.
