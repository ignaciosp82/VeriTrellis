## ADDED Requirements

### Requirement: CI-003 Reuse the full batch command in CI

CI SHALL use the public full-batch command to verify the configured checks and validate their current passing evidence.

#### Scenario: CI-003-01 Record evidence from the batch

- **GIVEN** the self-verification Git snapshot
- **WHEN** CI previews and approves the full batch
- **THEN** each selected check has current passing evidence in the resulting report
