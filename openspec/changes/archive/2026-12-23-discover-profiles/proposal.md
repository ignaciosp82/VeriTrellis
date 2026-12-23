# Proposal

## Why

[Issue #140](https://github.com/ignaciosp82/VeriTrellis/issues/140) asks for less onboarding work. After `vt init`, a person writes every profile by hand, although the project files already identify the Go module and the pytest suite.

## What Changes

- Add `vt profiles discover`. It proposes reusable groups with a `match_prefix` for the tests that no profile covers and explains each one.
- Flag ambiguous candidates and leave them out until the person selects them.
- Show the diff of `veritrellis.toml` and append the groups only with the digest of the reviewed proposal.

## Capabilities

### New Capabilities

- `profile-management` covers proposing and applying profile changes.

### Modified Capabilities

## Impact

A new command, its reference page and the agent skill. No schema change, new dependency or change to existing profiles, approvals or evidence.
