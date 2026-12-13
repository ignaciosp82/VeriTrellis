## ADDED Requirements

### Requirement: DST-002 Verify a published release from a downstream project

A JavaScript project SHALL be able to install a fixed release candidate and verify a linked scenario with the published CLI in GitHub Actions.

#### Scenario: DST-002-01 Run downstream verification

- **GIVEN** a digest-verified release archive and a JavaScript project with a mapped test
- **WHEN** CI runs the approved verification batch for passing and failing implementations
- **THEN** the passing run records current passing evidence, the failing run exits unsuccessfully with recorded failure evidence, and both publish their reports
