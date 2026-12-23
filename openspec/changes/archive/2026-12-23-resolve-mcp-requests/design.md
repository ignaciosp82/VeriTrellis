# Design

## Context

A request stores the declared operation of each check. `vt requests` resolves the plans in the person's environment and shows the digest.

## Goals / Non-Goals

Give agents the selection rules of the CLI without giving them an approval. New runners, wider selections than one requirement and grouping of pytest or JUnit checks stay out.

## Decisions

- The preview and the request share one resolver, so a request cannot differ from its preview at the same commit. The preview needs the same permission and clean commit, and returns no digest.
- A blocked selector refuses the whole request. Dropping it silently would make a partial run look complete. Criteria without a runnable check are recorded as excluded.
- A reusable group as `profile` selects only the checks that it resolves. An exact profile keeps precedence and appears as excluded.
- `go_group` in a request comes from the declared commands. The review groups the resolved plans again, and the digest covers those. After the run, the request stores the groups that were launched.
- `isolated` belongs to the request. A person who wants another plan rejects it or uses `vt verify`.
- The payload is JSON, so the new fields need no schema change.

## Risks / Trade-offs

Requests that were pending before the upgrade are now grouped at review. Their digest is computed at that moment, so the person still approves what runs.
