# Proposal

## Why

[Issue #144](https://github.com/ignaciosp82/VeriTrellis/issues/144) asks for evidence before v0.11.0 recommends grouped runs: the same outcome for every check, the same approval boundaries, and measured costs that others can reproduce.

## What Changes

- Add `scripts/benchmark_grouping.py`, which generates a project with Go, pytest and JUnit XML tests and compares standalone, grouped and `--isolated` runs. It also measures this repository against an older configuration.
- Run its equivalence checks on Linux, macOS and Windows in CI, and map them to self-verification.
- Read a shared executable and query a shared Docker image once per plan, which the first measurements showed to dominate large plans.
- Publish the measurements with their environment and reproduction steps.

## Capabilities

### New Capabilities

### Modified Capabilities

- `ci-self-verification` adds the comparison of grouped and standalone runs.
- `safe-execution` adds the single resolution of shared execution contexts.

## Impact

CI, a script, a self-verification profile, the documentation and the planning step of `vt`. Plan digests, evidence and commands do not change.
