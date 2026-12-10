## ADDED Requirements

### Requirement: EVD-006 Report current conformity

`vt status` SHALL summarize criterion and requirement states from evidence matching the current verification plan.

#### Scenario: EVD-006-01 Report mixed verification

- **GIVEN** a requirement with one criterion supported by a current pass and another criterion without current evidence
- **WHEN** the user runs `vt status`
- **THEN** the requirement is `PARTIALLY_VERIFIED` and the summary identifies the verified and pending criteria

#### Scenario: EVD-006-02 Exclude a pass after a revision change

- **GIVEN** a criterion verified at a previous commit with no evidence at the current commit
- **WHEN** the user runs `vt status --format json`
- **THEN** the criterion is pending and the previous pass is excluded from verified metrics

#### Scenario: EVD-006-03 Prefer the latest matching outcome

- **GIVEN** a pass followed by a failure for the same check and current verification plan
- **WHEN** the user queries status
- **THEN** the current failure is reflected in the requirement state
