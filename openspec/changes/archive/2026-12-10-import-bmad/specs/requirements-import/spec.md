## ADDED Requirements

### Requirement: IMP-012 Import BMAD requirements and story criteria

VeriTrellis SHALL discover configured BMAD planning and story documents and retain identified requirements, story acceptance criteria, and source references.

#### Scenario: IMP-012-01 Import a BMAD planning document and story

- **GIVEN** configured BMAD planning documents and stories with identified requirements and acceptance criteria
- **WHEN** the operator scans and applies the import
- **THEN** the CLI identifies the sources as BMAD, keeps their requirements and criteria attached to the appropriate source, and preserves their source lines
