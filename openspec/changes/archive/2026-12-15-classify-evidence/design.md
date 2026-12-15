## Context

Current checks can validate retained results for other releases.

## Goals / Non-Goals

Preserve verdicts and historical provenance. Avoid inferring test coverage from arbitrary commands.

## Decisions

Persist type and origin at execution. Derive method and freshness from the observation and current selection. Count verified criteria once per metric over all criteria. Mixed criteria can appear in both metrics.

## Risks / Trade-offs

Legacy records have unknown provenance. Profile declarations are project assertions, not provider attestations.
