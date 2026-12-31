## ADDED Requirements

### Requirement: EVD-036 Preserve compact requirement history

The history command SHALL report identical entries for the same evidence in compact and legacy layouts.

#### Scenario: EVD-036-01 Compare compact retries

- **WHEN** a complete group with missing and shared observations is retried
- **THEN** its requirement history matches the equivalent legacy evidence including previous results
