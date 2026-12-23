# Proposal

## Why

[Issue #143](https://github.com/ignaciosp82/VeriTrellis/issues/143) uses this repository as the pilot for reusable profiles. Its configuration repeated the same Go command 92 times, every new test needed a profile and a mapping, and each test started its own process.

## What Changes

- Replace the standalone Go profiles with two reusable groups, one for `cmd/vt` and one for `internal/`, that run each package once.
- Keep named checks for the nine tests with their own timeout, and every special-purpose profile as it was.
- Verify a parent from before the migration with the proposed profiles, so the comparison keeps its base results.

## Capabilities

### New Capabilities

### Modified Capabilities

- `ci-self-verification` adds grouped Go checks and the comparison across the migration.

## Impact

`verification/verification.toml`, `scripts/self_verify.py` and the self-verification docs. `vt` does not change.
