## ADDED Requirements

### Requirement: EVD-024 Store large SQLite groups compactly

Local history SHALL avoid repeated graph rows for large single-group runs while preserving observed outcomes and atomic publication.

#### Scenario: EVD-024-01 Attribute batched evidence

- **WHEN** a verification group inserts multiple evidence records
- **THEN** each result receives its own correct identity and a short write rolls back the group

#### Scenario: EVD-024-02 Reconstruct compact snapshots

- **WHEN** two large runs reuse definitions
- **THEN** each snapshot preserves its own observations, process, selection and links and storage accounting distinguishes shared bytes

#### Scenario: EVD-024-03 Reject damaged compact records

- **WHEN** required observations or links are lost or modified
- **THEN** publication or reconstruction fails without exposing partial results

#### Scenario: EVD-024-04 Isolate incremental runs

- **WHEN** multiple processes publish separate groups against a large active scope
- **THEN** the committed partial run and the completed run retain distinct attempts even when sharing a catalog, and damaged definitions fail the read
