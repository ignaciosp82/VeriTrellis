## ADDED Requirements

### Requirement: IMP-013 Import ZeeSpec dimension descriptions

VeriTrellis SHALL discover configured ZeeSpec dimension files and recognized CLI exports, preserving authored descriptions, explicit criteria and original locations.

#### Scenario: IMP-013-01 Import ZeeSpec source and export

- **GIVEN** filled ZeeSpec dimensions, a scaffold placeholder and a combined export repeating one dimension
- **WHEN** the operator scans and applies the import
- **THEN** the CLI preserves authored dimensions and explicit criteria, keeps each repeated dimension once, and excludes scaffold examples and generated agent instructions
