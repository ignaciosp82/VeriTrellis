## ADDED Requirements

### Requirement: EVD-025 Check compact evidence attribution

The SQLite provider SHALL reject disagreement between an observed compact snapshot and the original evidence identity or context.

#### Scenario: EVD-025-01 Detect reassigned observations

- **WHEN** a linked observation changes criterion, profile, plan or context
- **THEN** reconstruction fails without returning a partial snapshot

#### Scenario: EVD-025-02 Reject unreadable project identities

- **WHEN** a local project identifier exceeds the storage key limit
- **THEN** capture and diagnostics reject it before any snapshot can be committed
