## ADDED Requirements

### Requirement: EVD-044 Enforce signing key lifecycle

Official shared history SHALL require protected key authority and independent publication timing. Retirement SHALL preserve eligible earlier history and revocation SHALL quarantine all affected evidence without deleting audit history.

#### Scenario: EVD-044-01 Rotate signing authority

- **WHEN** a key is replaced or retired
- **THEN** require an explicit grant for the replacement and reject publication at or after retirement under the old key

#### Scenario: EVD-044-02 Reject backdating and quarantine

- **WHEN** trusted timing is unavailable, mismatched or invalid, or the key is revoked
- **THEN** exclude the evidence from official use while retaining the signed record and lifecycle events
