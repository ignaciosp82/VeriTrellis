# Proposal

## Why

[Issue #144](https://github.com/ignaciosp82/VeriTrellis/issues/144) asks for evidence before v0.11.0 recommends grouped runs: the same outcome for every check, the same approval boundaries, and measured costs that others can reproduce.

## What Changes

- Add `scripts/benchmark_grouping.py`, which generates a project with Go, pytest and JUnit XML tests and compares standalone, grouped and `--isolated` runs. It also measures this repository against an older configuration.
- Run its equivalence checks on Linux, macOS and Windows in CI, and map them to self-verification.
- Publish the measurements with their environment and reproduction steps.

## Capabilities

### New Capabilities

### Modified Capabilities

- `ci-self-verification` adds the comparison of grouped and standalone runs.

## Impact

CI, a script, a self-verification profile and the documentation. `vt` does not change.
