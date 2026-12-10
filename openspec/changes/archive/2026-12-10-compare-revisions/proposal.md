## Why

Evidence belongs to a revision. Operators need to select checks impacted by
changes and distinguish regressions from older failures.

## What Changes

- Add read-only `vt diff` and approved `vt verify --changed`.
- Use explicit requirement and criterion file links to estimate impact.
- Compare outcomes on the base and head only when the plans are comparable.

## Capabilities

### New Capabilities

- `revision-comparison`: impact analysis and regression reporting.

### Modified Capabilities

None.

## Impact

Git, YAML mapping configuration, verification plans and CLI reporting.
