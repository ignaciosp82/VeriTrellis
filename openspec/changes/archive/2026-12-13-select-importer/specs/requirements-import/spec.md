## ADDED Requirements

### Requirement: IMP-015 Select a requirement importer explicitly

VeriTrellis SHALL allow a project to persist an explicit importer for its configured sources and reuse it when checking imported requirements against their source.

#### Scenario: IMP-015-01 Override automatic recognition

- **GIVEN** a document readable by more than one importer
- **WHEN** the project explicitly selects an importer
- **THEN** discovery and import use that importer and verification validates the imported criteria against the same interpretation

#### Scenario: IMP-015-02 Reject incompatible sources

- **GIVEN** an explicit importer and an incompatible configured document
- **WHEN** the operator imports requirements
- **THEN** the CLI reports the source and importer and applies no changes

#### Scenario: IMP-015-03 Retain automatic recognition

- **GIVEN** a project with no explicit importer
- **WHEN** the operator scans or imports requirements
- **THEN** the existing automatic recognition rules apply
