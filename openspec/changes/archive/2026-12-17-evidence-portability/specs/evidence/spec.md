## ADDED Requirements

### Requirement: EVD-008 Move evidence between workspaces

VeriTrellis SHALL export the evidence of one commit as a signed bundle and import it only under the project's committed trust policy, without running commands.

#### Scenario: EVD-008-01 Round-trip a signed bundle

- **GIVEN** automated and manual evidence recorded for a commit and a signing key listed under `evidence.trust.keys`
- **WHEN** the user exports the bundle and imports it into a clean clone of the same project
- **THEN** the clone records the evidence with its signer and bundle, and status reports it as current when its context matches

#### Scenario: EVD-008-02 Reimport without duplicates

- **GIVEN** a bundle that was already imported, or that was exported from the same database
- **WHEN** the user imports it again
- **THEN** no record is added and the existing records are counted as already present

#### Scenario: EVD-008-03 Reject untrusted or altered bundles

- **GIVEN** a bundle with altered evidence, an unexpected or traversing entry, an unlisted signer, another project ID or an unknown commit
- **WHEN** the user imports it
- **THEN** the import is rejected with the reason and no evidence is written

#### Scenario: EVD-008-04 Keep evidence historical when the context differs

- **GIVEN** imported automated evidence recorded with another executable
- **WHEN** the trust policy uses `strict` matching
- **THEN** the evidence remains in history but is excluded from current conformity, while `portable` matching counts it

#### Scenario: EVD-008-05 Require a stable project identity

- **GIVEN** a configuration without `project.id`
- **WHEN** the user exports evidence
- **THEN** the export fails and suggests an identity to commit
