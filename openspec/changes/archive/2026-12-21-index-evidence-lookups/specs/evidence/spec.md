## MODIFIED Requirements

### Requirement: EVD-006 Report current conformity

`vt status` SHALL summarize criterion and requirement states from evidence matching the current verification plan.

#### Scenario: EVD-006-04 Read long histories through an index

- **GIVEN** a schema 9 database with many automated and manual records per criterion
- **WHEN** a command that writes upgrades it and the user then queries status
- **THEN** the database is at schema 10, evidence is looked up by criterion, recording time and ID without a full scan or sort, and status lists the same evidence in the same newest-first order as before the upgrade, also when a read-only command opens the database before the upgrade
