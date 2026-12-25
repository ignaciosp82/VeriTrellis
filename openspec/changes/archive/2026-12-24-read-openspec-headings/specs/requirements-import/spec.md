## MODIFIED Requirements

### Requirement: IMP-009 Import Spec Kit feature specifications

VeriTrellis SHALL discover configured Spec Kit specifications and retain functional requirements, story acceptance scenarios and feature success criteria.

#### Scenario: IMP-009-01 Import two Spec Kit features

- **GIVEN** two configured Spec Kit feature documents that reuse a functional requirement ID and include story acceptance scenarios
- **WHEN** the operator scans and applies the import
- **THEN** both features are recognized as Spec Kit, their functional requirements keep distinct source-qualified references, and each scenario remains associated with its original story

#### Scenario: IMP-009-02 Read items that authors regroup or insert

- **GIVEN** functional requirements under extra headings, with IDs such as `FR-001a` or a dash instead of a colon, and a story title after a colon
- **WHEN** VeriTrellis imports the document
- **THEN** every functional requirement and the story with its scenarios are imported

### Requirement: IMP-016 Respect imported document structure

Importers SHALL preserve source context and explicit associations.

#### Scenario: IMP-016-01 Scope OpenSpec scenarios

- **WHEN** a UTF-8 document with a BOM contains a commented scenario and a sibling notes section
- **THEN** only the visible scenario within the requirement is attached

#### Scenario: IMP-016-02 Retain Spec Kitty table fields

- **WHEN** a requirement table includes a threshold and status
- **THEN** the description retains both named values and the original requirement ID

#### Scenario: IMP-016-03 Ignore a byte order mark

- **WHEN** a Spec Kit, ZeeSpec, BMAD or OpenSpec document starts with a UTF-8 byte order mark
- **THEN** the importer recognizes it and reads the same requirements as without the mark

#### Scenario: IMP-016-04 Keep grouped subsections in place

- **WHEN** Spec Kit success criteria or SpecTorque acceptance criteria are grouped under subheadings
- **THEN** the outcomes remain under one requirement and subheadings, notes and tables are not imported as criteria

#### Scenario: IMP-016-05 Tell inline code from a code block
- **GIVEN** a line that starts with inline code between triple backticks
- **WHEN** VeriTrellis imports the document
- **THEN** the requirements and scenarios after that line are imported

#### Scenario: IMP-016-06 Read every heading that OpenSpec accepts

- **GIVEN** an OpenSpec document whose headings use other letter case, tabs, closing hashes, skipped heading levels or no `Requirement:` and `Scenario:` labels
- **WHEN** VeriTrellis imports it
- **THEN** it imports the same requirements and scenarios as OpenSpec, and reports a conflict for a label without a name
