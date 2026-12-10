## ADDED Requirements

### Requirement: IMP-011 Import Kiro feature and bugfix specifications

VeriTrellis SHALL recognize configured Kiro feature and bugfix specs and preserve their verifiable criteria and source locations.

#### Scenario: IMP-011-01 Import feature and bugfix criteria

- **GIVEN** configured Kiro feature requirements and a bugfix document describing current, expected and unchanged behavior
- **WHEN** the operator scans and applies the import
- **THEN** the CLI identifies both sources as Kiro, preserves feature and bugfix criteria with their source references, and excludes the defective behavior from conformity
