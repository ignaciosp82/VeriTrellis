## ADDED Requirements

### Requirement: EVD-019 Store normalized SQLite history locally

Local verification SHALL retain invocation and observed process facts in the configured SQLite database offline, together with the existing evidence projection.

#### Scenario: EVD-019-01 Read a durable snapshot

- **WHEN** a provider publishes a valid run, reopens and reads by project and run
- **THEN** it returns the same validated facts and rejects conflicting or cross-project access

#### Scenario: EVD-019-02 Record real commands atomically

- **WHEN** an approved verification records evidence
- **THEN** the corresponding normalized observations and evidence commit together or both roll back

#### Scenario: EVD-019-03 Respect storage boundaries

- **WHEN** a read is missing or exceeds supported bounds
- **THEN** the reader fails without writing or returning incomplete data
