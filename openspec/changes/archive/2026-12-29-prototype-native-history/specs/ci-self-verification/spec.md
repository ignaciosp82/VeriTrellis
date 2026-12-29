## ADDED Requirements

### Requirement: CI-015 Isolate the native history prototype

The opt-in native experiment SHALL use disposable databases distinct from production and preserve evidence identity, ordering and atomicity.

#### Scenario: CI-015-01 Exercise native writers

- **WHEN** grouped writes and signed imports use the short history key
- **THEN** IDs remain unique, repeats retain attribution and failed writes leave no partial evidence
