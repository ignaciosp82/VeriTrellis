# Proposal

## Why

[Issue #141](https://github.com/ignaciosp82/VeriTrellis/issues/141): projects from before reusable profiles repeat the same command in every profile. Moving them by hand risks changing a check or losing the comparison with earlier evidence.

## What Changes

- Add `vt profiles migrate`. It moves repeated profiles into named checks of a reusable group and lists the profiles it keeps.
- Explain which checks keep their plan and which would lose comparable evidence. The latter need `--change-arguments`.
- Apply with the digest of the reviewed diff and restore the previous file on failure.

## Capabilities

### New Capabilities

### Modified Capabilities

- `profile-management` adds the migration of standalone profiles.

## Impact

A new command, its reference page and the agent skill. Mapping files, the database and existing profiles outside the migration do not change.
