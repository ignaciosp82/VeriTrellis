## MODIFIED Requirements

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
