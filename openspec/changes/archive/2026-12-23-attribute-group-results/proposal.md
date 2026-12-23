# Proposal

## Why

[Issue #138](https://github.com/ignaciosp82/VeriTrellis/issues/138). One failing test in a grouped Go package turned every passing sibling into `ERROR`, and one missing test did the same to the whole group. Operators had to repeat the batch in isolation to learn what the process had already reported.

## What Changes

- A passing case of a failing package is recorded as `PASSED` when a failed case of the group explains the exit.
- A case that never ran or never finished is an `ERROR` of its own and leaves the other cases alone.
- A stream that is truncated, malformed, duplicated or contradictory still gives no case any credit.
- The output limit of a group grows with its cases, so tests that fit alone also fit together.

## Capabilities

### New Capabilities

### Modified Capabilities

- `safe-execution` defines how a grouped Go run is attributed to its cases.

## Impact

Grouped Go results, local and in Docker. Plans, approvals, commands, isolated checks and the database schema stay the same.
