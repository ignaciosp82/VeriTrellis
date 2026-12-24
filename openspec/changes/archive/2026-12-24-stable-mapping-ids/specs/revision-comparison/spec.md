## MODIFIED Requirements

### Requirement: REG-001 Compare verification evidence between revisions

VeriTrellis SHALL distinguish a regression from a preexisting failure or a missing comparable result by comparing evidence on the base and head revisions.

#### Scenario: REG-001-01 Report a confirmed regression

- **GIVEN** a mapped file changed between two commits and the same check passed on the base
- **WHEN** an approved changed batch records a comparable failure on the head and the operator runs `vt diff`
- **THEN** the CLI reports a regression with the base and head evidence

#### Scenario: REG-001-02 Explain a base missing from a shallow clone

- **GIVEN** a shallow clone without the base commit
- **WHEN** the user compares revisions
- **THEN** the error says that the clone is shallow and how to fetch the history
