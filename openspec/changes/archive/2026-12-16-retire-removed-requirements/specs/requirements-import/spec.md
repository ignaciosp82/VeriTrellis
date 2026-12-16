## ADDED Requirements

### Requirement: IMP-017 Retire missing requirements and criteria

The importer SHALL preview retirements and atomically reconcile active requirements and criteria on apply, preserving identities and evidence for history and restoration.

#### Scenario: IMP-017-01 Reimport a smaller specification

- **WHEN** an import removes a requirement and a criterion of another requirement
- **THEN** current coverage excludes them, comparisons against the recorded base show removals and history remains accessible
- **AND** importing the original specification again restores the same identities.
