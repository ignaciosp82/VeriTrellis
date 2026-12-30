## ADDED Requirements

### Requirement: EVD-032 Scope template reuse to one consistent read

A sequential reader SHALL reuse a verified definition only within its own isolated read transaction and validate every run independently.

#### Scenario: EVD-032-01 Detect corruption across visits

- **WHEN** a previously verified template changes between read transactions
- **THEN** the next visit rejects the damaged definition before delivering a snapshot
