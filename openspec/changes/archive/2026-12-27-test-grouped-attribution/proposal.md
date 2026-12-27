## Why

Issue #206 protects grouped execution before #148 changes how evidence is stored. A passing sibling must never mask a failure or an absent report.

## What Changes

Exercise isolated and grouped retries against the same fixture, stale approvals and missing reports. Reuse the Go cancellation test to verify interrupted execution leaves no evidence.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. Regression tests exercise existing contracts.

## Impact

Only cmd/vt integration tests. No runtime, schema or dependency changes.
