## ADDED Requirements

### Requirement: EVD-017 Scope immutable history objects

The internal model SHALL identify immutable content by SHA-256 over a canonical project, type, schema version and payload while retaining separate observations.

#### Scenario: EVD-017-01 Preserve identity and isolation

- **WHEN** equivalent objects are retained or a restored scope is replayed in another order
- **THEN** reuse identical content and membership without sharing keys across projects, types or schemas

#### Scenario: EVD-017-02 Reject invalid objects

- **WHEN** a definition contains invalid UTF-8 or stored content differs from its identity
- **THEN** reject it without overwriting stored objects

### Requirement: EVD-018 Require history provider guarantees

The internal contract SHALL separate snapshot reads, atomic publication and optional synchronization and refuse missing mandatory guarantees before writing.

#### Scenario: EVD-018-01 Negotiate before mutation

- **WHEN** a provider is read-only or lacks a required security or atomicity capability
- **THEN** reject publication before invoking its writer

#### Scenario: EVD-018-02 Publish consistent snapshots

- **WHEN** a project publishes, retries or submits a conflicting run
- **THEN** readers observe complete isolated snapshots and failed writes preserve previous facts
