## ADDED Requirements

### Requirement: EVD-037 Reject conflicting evidence replays

Import and preview SHALL reject binary UID aliases and conflicting immutable evidence fields, including attribution and execution metadata.

#### Scenario: EVD-037-01 Reject changed records

- **WHEN** a signed record collides with a different stored review or automated attempt
- **THEN** reject the entire bundle without increasing the evidence count

### Requirement: EVD-038 Enforce committed import trust

Import SHALL compare the local project identity and trust policy with the configuration committed at HEAD.

#### Scenario: EVD-038-01 Reject local trust overrides

- **WHEN** a local edit changes a signer, matching mode or project identity
- **THEN** preview and import reject the policy without recording evidence

### Requirement: EVD-039 Preserve snapshot text

History publication SHALL reject malformed UTF-8 before JSON serialization can replace identity or decision bytes.

#### Scenario: EVD-039-01 Reject malformed provenance

- **WHEN** a revision, reviewer or decision contains invalid UTF-8
- **THEN** the provider writer is never called
