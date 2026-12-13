## MODIFIED Requirements

### Requirement: DST-002 Verify a published release from a downstream project

A JavaScript project SHALL be able to install a pinned release and verify a linked scenario with the published CLI on Linux, Windows, and macOS in GitHub Actions.

#### Scenario: DST-002-01 Run downstream verification

- **GIVEN** digest-verified release archives and a JavaScript project with a mapped test
- **WHEN** CI runs the approved verification batch for the passing implementation on Linux, Windows, and macOS and for the failing implementation on Linux
- **THEN** each passing job records current passing evidence, the Linux failure exits unsuccessfully with recorded failure evidence, and every job uploads its verification plan and reports
