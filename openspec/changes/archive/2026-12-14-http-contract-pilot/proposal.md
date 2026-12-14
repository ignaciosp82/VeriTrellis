## Why

Show that VeriTrellis can use an HTTP consumer contract as revision-bound evidence for an imported scenario.

## What Changes

- Add a standalone HTTP pilot whose health endpoint is described by OpenAPI 3.1.
- Map the response contract test to an OpenSpec scenario and verify it through an approved `vt` profile.
- Demonstrate a passing revision and a regression caused by removing a required response field.

## Capabilities

### Added Capabilities

- `contract-testing`
