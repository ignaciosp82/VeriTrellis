## ADDED Requirements

### Requirement: IMP-007 Import identified requirements from generic Markdown

VeriTrellis SHALL discover configured Markdown sources and import identified requirement headings and acceptance criteria with their original IDs and source locations.

#### Scenario: IMP-007-01 Import a configured Markdown document

- **GIVEN** a project-relative Markdown pattern matching a document with a requirement heading and an identified criterion
- **WHEN** the user scans and applies the import
- **THEN** the CLI identifies the Markdown source and stores the original requirement and criterion IDs and source locations

#### Scenario: IMP-007-02 Keep OpenSpec interpretation on overlapping paths

- **GIVEN** a configured Markdown pattern matching a current OpenSpec capability
- **WHEN** the user runs `vt scan`
- **THEN** the capability is interpreted as OpenSpec and each requirement is reported once
