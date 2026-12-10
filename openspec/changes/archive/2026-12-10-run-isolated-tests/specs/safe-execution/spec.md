## ADDED Requirements

### Requirement: EXE-006 Run isolated checks in Docker

An approved Docker check SHALL execute a Git revision export with networking and host mounts disabled and with bounded container resources.

#### Scenario: EXE-006-01 Enforce the Docker boundary

- **GIVEN** a local Linux Docker engine and an approved profile with a pinned local image
- **WHEN** the operator verifies a mapped criterion
- **THEN** the check runs inside the constrained container using the Git export and the result is stored for that commit

#### Scenario: EXE-006-02 Refuse unavailable isolation

- **GIVEN** a profile requiring Docker and an unavailable engine or image
- **WHEN** the operator requests verification
- **THEN** VeriTrellis reports `BLOCKED`, starts no local test process, and creates no verification evidence
