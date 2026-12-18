## MODIFIED Requirements

### Requirement: EVD-008 Move evidence between workspaces

VeriTrellis SHALL export the evidence of one commit as a signed bundle and import it only under the project's committed trust policy, without running commands.

#### Scenario: EVD-008-06 Order imported evidence by when it was recorded

- **GIVEN** a bundle with a failure recorded before a local pass of the same check and commit
- **WHEN** the user imports the bundle after the local run
- **THEN** status and the trend both report the newer local pass, and a bundle whose timestamps are not in the millisecond format vt records is rejected

#### Scenario: EVD-008-07 Fingerprint the exported commit's configuration

- **GIVEN** a working tree with an uncommitted edit to `veritrellis.toml`
- **WHEN** the user exports the evidence of the committed revision
- **THEN** the manifest fingerprints the configuration and mappings as committed at that revision
