## Why

Projects can require stronger containment than the trusted local runner.

## What Changes

- Add an isolated Linux Docker execution mode.
- Run one approved check from a Git revision export in a constrained container.
- Block unavailable isolation without launching a local test process.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `safe-execution`: require and verify the Docker execution boundary.

## Impact

Verification plans, execution lifecycle, configuration documentation and
end-to-end isolation checks.
