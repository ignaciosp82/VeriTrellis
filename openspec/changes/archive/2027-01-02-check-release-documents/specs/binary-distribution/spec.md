## MODIFIED Requirements

### Requirement: DST-004 Include license documents in native releases

VeriTrellis SHALL package LICENSE and THIRD_PARTY_NOTICES.txt with each native executable and check their contents before running the packaged executable.

#### Scenario: DST-004-01 Check packaged license documents

- **WHEN** a release archive is checked
- **THEN** the project license and target-specific Go and dependency notices must match the expected documents
- **AND** missing or modified documents and blank project licenses fail the check
- **AND** TAR entries retain mode 0755 for vt and 0644 for the documents
