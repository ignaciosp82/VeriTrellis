# revision-comparison Specification

## Purpose

Identify checks potentially affected by Git changes and compare evidence across
revisions to distinguish regressions from preexisting failures and missing results.

## Requirements

### Requirement: REG-001 Compare verification evidence between revisions

VeriTrellis SHALL distinguish a regression from a preexisting failure or a missing comparable result by comparing evidence on the base and head revisions.

#### Scenario: REG-001-01 Report a confirmed regression

- **GIVEN** a mapped file changed between two commits and the same check passed on the base
- **WHEN** an approved changed batch records a comparable failure on the head and the operator runs `vt diff`
- **THEN** the CLI reports a regression with the base and head evidence

### Requirement: REG-002 Select affected checks

`vt verify --changed` SHALL select configured checks through explicit file relationships and require approval of the exact batch.

#### Scenario: REG-002-01 Preview a subset without executing tests

- **GIVEN** a mapped changed file, a changed file with unknown impact, and an unrelated configured check
- **WHEN** the operator previews the changed batch
- **THEN** the plan selects the mapped check, lists the unknown file, and creates no evidence
