# Proposal

## Why

The top-level `specs/` directory holds no specifications. It holds the configuration VeriTrellis uses to verify itself, while the requirements live in `openspec/specs/`. [Issue #134](https://github.com/ignaciosp82/VeriTrellis/issues/134) asks for a name that says so.

## What Changes

- Move the five files from `specs/` to `verification/` and update current scripts, docs and examples.
- Let self-verification compare against a parent that still has `specs/`.

## Capabilities

### New Capabilities

### Modified Capabilities

- `ci-self-verification` compares revisions across the rename.

## Impact

`scripts/self_verify.py`, `scripts/pilot_receipts.py`, documentation links and the moved files. `vt` and its users are not affected. Archived changes, `openspec/specs/`, discovery of `specs/` in user projects, and fixtures that describe a user project keep their paths.
