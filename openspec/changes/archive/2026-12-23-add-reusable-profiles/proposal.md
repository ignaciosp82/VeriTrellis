# Proposal

## Why

[Issue #135](https://github.com/ignaciosp82/VeriTrellis/issues/135) covers repeated runner settings for checks that differ only by selector. Share those settings while keeping each named check independently approvable.

## What Changes

- Add opt-in reusable Go, pytest and JUnit XML declarations with explicit named checks and timeout exceptions.
- Validate declarations before resolving tools. Preserve legacy profiles and custom commands.

## Capabilities

### New Capabilities

### Modified Capabilities

- `safe-execution` adds a contract for expanding explicit named checks without changing execution policy.

## Impact

Project configuration, examples, validation tests and self-verification mappings. No database or CLI changes. Automatic matching and grouped launches are separate issues.
