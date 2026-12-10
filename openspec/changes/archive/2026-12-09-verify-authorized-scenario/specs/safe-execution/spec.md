## ADDED Requirements

### Requirement: EXE-004 Approve a concrete execution plan

`vt verify` SHALL require approval of the exact execution plan before launching a trusted local check.

#### Scenario: EXE-004-01 Reject a stale plan approval

- **GIVEN** a digest from a dry run and a different clean revision at execution time
- **WHEN** the user supplies the earlier digest to `vt verify`
- **THEN** the CLI refuses approval and starts no test process
