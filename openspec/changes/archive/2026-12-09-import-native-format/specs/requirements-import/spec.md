## ADDED Requirements

### Requirement: IMP-008 Import versioned VeriTrellis YAML

VeriTrellis SHALL discover configured native YAML documents and import requirements and criteria from a supported schema version.

#### Scenario: IMP-008-01 Import a native requirement and criterion

- **GIVEN** a configured `.vt.yaml` or `.vt.yml` file with format `veritrellis`, schema version 1, and an identified requirement and criterion
- **WHEN** the user scans and applies the import
- **THEN** the CLI identifies the native format and stores the original IDs, titles, descriptions, and source locations

#### Scenario: IMP-008-02 Reject an unsupported schema version

- **GIVEN** a configured native YAML file with an unsupported schema version
- **WHEN** the user attempts to import requirements
- **THEN** the CLI reports the file and version and stores no changes from that import
