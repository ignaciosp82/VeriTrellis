## MODIFIED Requirements

### Requirement: EVD-004 Evaluate states deterministically

VeriTrellis SHALL return the same states and metrics for identical verification contexts and normalized inputs.

#### Scenario: EVD-004-01 Preserve failure precedence

- **GIVEN** a requirement with one current failed check and another blocked check
- **WHEN** the same inputs are evaluated in different orders
- **THEN** each evaluation returns `FAILED` and preserves both individual outcomes

#### Scenario: EVD-004-02 Require every profile that ran to pass

- **GIVEN** a test with current evidence under two profiles
- **WHEN** the latest attempt of one passed and that of the other failed, was skipped, timed out or ended in an error
- **THEN** the criterion is `FAILED` after a failure and `PENDING` otherwise
