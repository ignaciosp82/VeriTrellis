## ADDED Requirements

### Requirement: EVD-027 Reject incomplete imports

Each nonduplicate import SHALL write exactly one row before being counted.

#### Scenario: EVD-027-01 Roll back a silently skipped insert

- **WHEN** SQLite silently ignores an automated or manual insert in a signed import
- **THEN** the import fails and no new record from the bundle remains
