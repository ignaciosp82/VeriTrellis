## ADDED Requirements

### Requirement: CI-008 Replay isolation in the main verification plan

The main plan SHALL exercise the Docker boundary on a fresh snapshot and reject missing current evidence.

#### Scenario: CI-008-01 Require a successful isolation replay

- **WHEN** the main plan runs its isolation probe
- **THEN** the probe checks the approved Docker selector, current passing evidence and absence of container output on the host
