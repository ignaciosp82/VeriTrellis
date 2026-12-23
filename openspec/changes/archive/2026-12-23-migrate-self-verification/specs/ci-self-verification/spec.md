## ADDED Requirements

### Requirement: CI-011 Verify Go checks with grouped reusable profiles

Self-verification SHALL resolve the mapped Go tests of its packages through reusable profiles that group each package, and SHALL keep the coverage, individual outcomes and parent comparison of the profiles they replace.

#### Scenario: CI-011-01 Add a Go check with only a mapping

- **GIVEN** the mapped Go tests of the command and internal packages
- **WHEN** self-verification plans the full batch
- **THEN** exactly one reusable group covers each test, no standalone Go profile remains, and only checks with their own timeout are named

#### Scenario: CI-011-02 Compare with a parent from before the migration

- **GIVEN** a parent whose Go checks use standalone profiles
- **WHEN** the main job compares it with a migrated revision
- **THEN** the parent runs its own code, requirements and mappings with the proposed profiles, so shared checks keep their base evidence, and later parents use their own profiles
