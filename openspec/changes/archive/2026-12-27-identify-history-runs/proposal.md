## Why

#147 needs stable retry identity before process and storage integration. Commit, time and plan can coincide across invocations.

## What Changes

Allocate a project-local ID when starting an invocation. Admit immutable completed or interrupted run records with explicit selection and timing.

## Capabilities

### Modified Capabilities

- evidence: Preserve retries and handle run replays.

## Impact

Internal history graph and verification only. No database, CLI, MCP or transfer format changes.
