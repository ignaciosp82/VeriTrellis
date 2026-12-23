# Proposal

## Why

[Issue #137](https://github.com/ignaciosp82/VeriTrellis/issues/137) addresses repeated Go package startup in full and changed verification. Operators need to approve the exact filtered invocation while retaining evidence for every check.

## What Changes

- Allow reusable Go groups to opt into bounded package runs, with an isolated batch override.
- Show membership and effective commands in previews and bind them to approval.
- Require individual case evidence before granting credit, including in Docker.

## Capabilities

### New Capabilities

### Modified Capabilities

- `safe-execution` adds compatible package planning and guarded execution.

## Impact

Go profiles, batch planning, previews, local and Docker execution, tests and docs. Keep legacy, custom, single and agent-request invocations unchanged. Follow-up #138 covers fuller mixed-result and subtest attribution.
