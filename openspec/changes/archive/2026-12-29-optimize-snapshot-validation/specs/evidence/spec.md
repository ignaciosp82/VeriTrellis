## ADDED Requirements

### Requirement: EVD-028 Validate sequential snapshots independently

The history reader SHALL retain integrity checks and independent results across a sequence of snapshot reads.

#### Scenario: EVD-028-01 Detect corruption after a valid snapshot

- **WHEN** a sequence includes a damaged snapshot following a valid one
- **THEN** the damaged snapshot never reaches the visitor and previous results remain independent
