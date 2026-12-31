## ADDED Requirements

### Requirement: EVD-043 Isolate official history

Shared history SHALL scope identity, reads, writes and deduplication by project. Official eligibility SHALL require current signer authority and matching context independently.

#### Scenario: EVD-043-01 Project boundaries

- **WHEN** another project uses the same run ID or identical artifact bytes
- **THEN** isolate its records and reject unauthorized reads and writes before lookup

#### Scenario: EVD-043-02 Official decisions

- **WHEN** evidence is local, untrusted, revoked, stale or mismatched
- **THEN** deny official eligibility in strict and portable modes

#### Scenario: EVD-043-03 Missing local approval

- **WHEN** neither a local record nor a plan supplies approval
- **THEN** report no match
