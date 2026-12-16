## ADDED Requirements

### Requirement: IMP-016 Respect imported document structure

Importers SHALL preserve source context and explicit associations.

#### Scenario: IMP-016-01 Scope OpenSpec scenarios

- **WHEN** a UTF-8 document with a BOM contains a commented scenario and a sibling notes section
- **THEN** only the visible scenario within the requirement is attached

#### Scenario: IMP-016-02 Retain Spec Kitty table fields

- **WHEN** a requirement table includes a threshold and status
- **THEN** the description retains both named values and the original requirement ID
