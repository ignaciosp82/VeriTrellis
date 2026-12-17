## MODIFIED Requirements

### Requirement: IMP-010 Import Spec Kitty mission specifications

VeriTrellis SHALL recognize configured Spec Kitty mission specs and retain the source identifiers and locations of their requirements and scenarios.

#### Scenario: IMP-010-01 Import current, numbered and legacy Spec Kitty missions

- **GIVEN** configured Spec Kitty mission specs using the current nested requirement tables, numbered tables and legacy story layouts
- **WHEN** the operator scans and applies the import
- **THEN** the CLI identifies all as Spec Kitty, preserves their requirements, stories, scenarios and success criteria, and distinguishes repeated requirement IDs by source

## ADDED Requirements

### Requirement: IMP-016 Respect imported document structure

Importers SHALL preserve source context and explicit associations.

#### Scenario: IMP-016-03 Ignore a byte order mark

- **WHEN** a Spec Kit, ZeeSpec, BMAD or OpenSpec document starts with a UTF-8 byte order mark
- **THEN** the importer recognizes it and reads the same requirements as without the mark

#### Scenario: IMP-016-04 Keep grouped subsections in place

- **WHEN** Spec Kit success criteria or SpecTorque acceptance criteria are grouped under subheadings
- **THEN** the outcomes remain under one requirement and subheadings, notes and tables are not imported as criteria
