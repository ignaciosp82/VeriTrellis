## ADDED Requirements

### Requirement: CI-007 Detect gaps in project self-verification

The main self-verification job SHALL distinguish passing checks from verified criteria and fail on unreviewed gaps.

#### Scenario: CI-007-01 Detect coverage drift

- **WHEN** a criterion becomes pending outside the reviewed inventory, fails, or a gap is resolved
- **THEN** the job requires a correction and reports the affected IDs

#### Scenario: CI-007-02 Show full coverage

- **WHEN** selected checks pass with reviewed gaps
- **THEN** the summary shows the verified and total criterion counts separately from the check count
