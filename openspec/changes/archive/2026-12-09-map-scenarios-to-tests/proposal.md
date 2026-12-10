## Why

Imported OpenSpec scenarios have stable identities. Verification needs an
explicit link from each scenario to the test that checks it.

## What Changes

- Read explicit YAML mapping files configured under `[paths].mappings`.
- Show a requirement's criteria, sources and mapped test identifiers with
  `vt requirement <id>`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `traceability`: resolve configured test links for imported criteria.

## Impact

Project configuration, requirement queries, and the project's own mappings.
Execution and evidence generation will follow in a separate change.
