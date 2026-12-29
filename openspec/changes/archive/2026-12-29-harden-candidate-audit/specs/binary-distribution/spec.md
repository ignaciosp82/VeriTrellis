## ADDED Requirements

### Requirement: DST-005 Restrict publication to verified assets

The release workflow SHALL publish only the exact verified archive set and its manifest.

#### Scenario: DST-005-01 Reject unexpected assets

- **WHEN** a local release directory or the uploaded draft includes an unexpected asset
- **THEN** publication stops without deleting the unexpected asset
