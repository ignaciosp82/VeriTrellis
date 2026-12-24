# Proposal

## Why

A JUnit XML group accepted any failed case as the explanation of a nonzero exit. Tools also report errors of the whole run as cases. With Vitest, an unhandled error made the command fail while every check of the group was recorded as `PASSED`.

## What Changes

- A passing case keeps its result beside failures only if every failed case in the reports belongs to the group. Otherwise it is an `ERROR`, as it is when it runs alone.

## Capabilities

### New Capabilities

### Modified Capabilities

- `safe-execution` limits which failures explain the exit of a JUnit XML group.

## Impact

JUnit XML groups, which no release has published. Isolated checks, Go and pytest groups, approvals and the database schema stay the same.
