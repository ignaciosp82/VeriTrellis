# Proposal

## Why

[Issue #136](https://github.com/ignaciosp82/VeriTrellis/issues/136) addresses duplicated selectors in mappings and reusable profile declarations. A mixed-language project needs explicit runner boundaries and predictable selection.

## What Changes

- Allow opt-in literal selector prefixes on reusable profiles. Prefer existing exact bindings.
- Infer one matching check for a single criterion or require an explicit choice. Explain unsupported, invalid and ambiguous cases before approval.
- Share resolution across single, full and changed checks and show selectors alongside commands.

## Capabilities

### New Capabilities

### Modified Capabilities

- `safe-execution` specifies deterministic resolution under the existing execution policy.

## Impact

Configuration, planning, preview diagnostics, tests and user documentation. No runner grouping, schema migration or new dependencies.
