## MODIFIED Requirements

### Requirement: CI-009 Compare self-verification snapshots

When CI supplies a source parent, self-verification SHALL verify the base and head in one database and identify their source commits.

#### Scenario: CI-009-01 Report the source comparison

- **WHEN** the main job verifies a source revision with a parent
- **THEN** its report contains both snapshot revisions and evidence for shared checks, and the job records both source commits

#### Scenario: CI-009-02 Compare across the configuration rename

- **GIVEN** a parent that keeps the self-verification configuration in `specs/` or in `verification/`
- **WHEN** the main job compares it with the proposed revision
- **THEN** both snapshots use the same configuration path and every check keeps the comparison it had before the rename
