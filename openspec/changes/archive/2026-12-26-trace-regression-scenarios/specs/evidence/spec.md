## MODIFIED Requirements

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

#### Scenario: EVD-006-04 Read long histories through an index

- **GIVEN** a schema 9 database with many automated and manual records per criterion
- **WHEN** a command that writes upgrades it and the user then queries status
- **THEN** the database is at schema 10, evidence is looked up by criterion, recording time and ID without a full scan or sort, and status lists the same evidence in the same newest-first order as before the upgrade, also when a read-only command opens the database before the upgrade

#### Scenario: EVD-006-05 Preserve mixed evidence on reimport

- **GIVEN** a passing automated check and a pending manual scenario under one requirement
- **WHEN** the operator reapplies the same import before and after the manual pass
- **THEN** status and JSON retain both scenarios, and the 100% gate stays indeterminate until both pass
