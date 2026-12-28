## ADDED Requirements

### Requirement: EVD-023 Verify SQLite history parity and cost

The project SHALL check history decisions across SQLite upgrades and report storage costs against documented calibration targets.

#### Scenario: EVD-023-01 Compare trusted history decisions

- **WHEN** a legacy project with mixed attempts is upgraded
- **THEN** the same inputs return identical evidence, trends, flaky groups and gate decisions

#### Scenario: EVD-023-02 Measure history storage

- **WHEN** the history workload is exercised
- **THEN** the benchmark checks retained outcomes and reports storage and timing with explicit workload limits

#### Scenario: EVD-023-03 Preserve links on publication

- **WHEN** SQLite silently ignores insertion of a required evidence link for a new run
- **THEN** the group fails and leaves neither compatibility evidence nor a partial snapshot
