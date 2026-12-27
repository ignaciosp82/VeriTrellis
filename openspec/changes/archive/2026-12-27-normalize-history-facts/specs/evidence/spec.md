## ADDED Requirements

### Requirement: EVD-014 Separate process and result facts

The internal graph SHALL count process duration once and attribute only observed cases to selected checks.

#### Scenario: EVD-014-01 Preserve mixed and missing cases

- **WHEN** a process reports a shared pass and a failure but omits another selected case
- **THEN** the shared case supports both selected criteria, the failure survives and the missing case has no evidence

#### Scenario: EVD-014-02 Reject inconsistent attribution

- **WHEN** a process has invalid timing or an evidence link names an incompatible case or mapping
- **THEN** validation rejects the graph

### Requirement: EVD-015 Preserve historical definitions

The model SHALL retain immutable requirement and criterion versions in project-local import snapshots.

#### Scenario: EVD-015-01 Restore a definition

- **WHEN** imports add, edit, retire and restore a criterion
- **THEN** prior memberships survive and identical restored versions are reused

#### Scenario: EVD-015-02 Distinguish missing scope and selection

- **WHEN** a caller queries a missing import, an explicit empty import or an unselected member
- **THEN** each is distinguishable and competing versions of one parent within a scope are rejected

### Requirement: EVD-016 Preserve verification context

The graph SHALL reuse immutable profiles, mappings and context versions while preserving matching rules.

#### Scenario: EVD-016-01 Revert a profile

- **WHEN** a profile changes and reverts
- **THEN** its original version is reused and prior evidence stays stale on a different revision

#### Scenario: EVD-016-02 Match the original context

- **WHEN** a consumer compares local, portable, strict or manual evidence
- **THEN** matching requires the corresponding fingerprint and compatible mapping and rejects unresolved references
