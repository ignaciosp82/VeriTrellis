## Why

SpecTorque can generate Markdown specifications and export their content in
CLI JSON. VeriTrellis needs to import those requirements for verification.

## What Changes

- Read SpecTorque generated specifications and content-bearing CLI exports.
- Retain requirement and criterion references with original artifact locations.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `requirements-import`: support SpecTorque generated specifications.

## Impact

Source recognition, parsing, documentation and verification tests.
