## ADDED Requirements

### Requirement: EVD-034 Reject malformed snapshot records

Snapshot readers SHALL check every definition reference and require text fact identities.

#### Scenario: EVD-034-01 Reject malformed records

- **WHEN** a run contains an extra orphan definition reference or a binary fact kind or ID
- **THEN** independent and cached reads reject it without returning a partial snapshot

### Requirement: EVD-035 Preserve evidence identity across imports

Import SHALL reject a UID already assigned to the opposite evidence kind, including during dry runs.

#### Scenario: EVD-035-01 Reject cross-kind collisions atomically

- **WHEN** a signed bundle reuses a stored manual UID for automated evidence or vice versa
- **THEN** the complete import is rejected without adding any records
