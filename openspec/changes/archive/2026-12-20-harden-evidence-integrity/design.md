## Context
The audit reproduced incorrect scanner attribution, false recoveries and exports that cannot round-trip.

## Goals / Non-Goals
Keep CLI and MCP conclusions consistent. Preserve v1 bundles and schema 9. Performance changes remain separate.

## Decisions
Compare paths relative to the execution root. Share severity defaults between profile resolution paths. Mark empty imports explicitly with a reserved zero membership pair. Select historical export rows by revision, including retired identities. Enforce entry and archive bounds before publishing. Retain unknown-context evidence in history but exclude it from flaky groups. Distinguish omitted and explicit attempt thresholds.

## Risks / Trade-offs
Earlier empty imports cannot be distinguished retrospectively. Reimport to record the marker. Unknown contexts cannot establish comparability. Boundary checks prevent unusable archives but do not stream large exports.
