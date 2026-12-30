## ADDED Requirements

### Requirement: EVD-031 Bound snapshot payloads by stored byte length

Snapshot queries SHALL enforce payload limits in bytes before transferring values to the decoder.

#### Scenario: EVD-031-01 Reject oversized records

- **WHEN** a fact or shared definition exceeds the payload limit in bytes, including text with fewer characters than bytes
- **THEN** the reader rejects the record without returning its payload
