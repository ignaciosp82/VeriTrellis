## ADDED Requirements

### Requirement: EVD-021 Preserve attempts through bounded history compression

SQLite history SHALL retain independent invocation identities, durations and errors through versioned lossless fact encoding and bounded writes.

#### Scenario: EVD-021-01 Read repeated attempts selectively

- **WHEN** a caller reads one of one hundred repeated attempts
- **THEN** the selected attempt retains its duration and error without decoding unrelated runs

#### Scenario: EVD-021-02 Reject malformed blocks

- **WHEN** a selected block is truncated, oversized, inconsistent or unsupported
- **THEN** the read fails without partial results and valid legacy JSON remains readable

#### Scenario: EVD-021-03 Keep batches atomic

- **WHEN** a write fails after an earlier batch in the same publication
- **THEN** the transaction rolls back without committing a partial group
