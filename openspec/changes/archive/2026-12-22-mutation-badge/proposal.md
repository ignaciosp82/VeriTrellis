## Why

Mutation reports are recorded as evidence (MUT-002), but the published badges do not show them. Issue #50 (DESIGN 13.7, milestone v0.10.0) asks for a mutation indicator.

## What Changes

- `vt badges` writes a `mutation` badge with the score of the current reports.
- The JSON report exposes the counts behind it as `summary.mutation_scores`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- verification-badges: show the mutation score (BDG-004).

## Impact

`internal/project` report summary, `cmd/vt badges`, `scripts/gate_pilot.py`, documentation. Projects without mutation profiles get one more grey file, as with `security`.
