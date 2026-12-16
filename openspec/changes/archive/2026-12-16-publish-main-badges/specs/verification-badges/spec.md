## ADDED Requirements

### Requirement: BDG-002 Refresh repository badges from main

Main CI SHALL update the six README images and report link in one commit for the verified source revision.

#### Scenario: BDG-002-01 Publish a complete snapshot

- **WHEN** a current main run produces a full badge set
- **THEN** the commit includes the six images and matching run reference, uses the designated identity and skips recursive CI

#### Scenario: BDG-002-02 Protect published results

- **WHEN** the artifact is incomplete, belongs to another revision or main has advanced
- **THEN** publication preserves the existing remote snapshot
