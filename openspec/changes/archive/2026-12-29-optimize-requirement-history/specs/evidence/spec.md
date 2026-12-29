## ADDED Requirements

### Requirement: EVD-026 Read one requirement efficiently

The SQLite history reader SHALL use scoped evidence reads and preserve the chronological history of each requirement without materializing unrelated detail.

#### Scenario: EVD-026-01 Preserve attempts across storage layouts

- **WHEN** a user reads a requirement with automated and manual attempts
- **THEN** legacy and compact history retain identity, attribution, ordering and previous results, and unreadable scan or mutation summaries fail the read
