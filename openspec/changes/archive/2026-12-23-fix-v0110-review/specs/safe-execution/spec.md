## MODIFIED Requirements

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

#### Scenario: EXE-006-03 Tell a slow engine from a missing one

- **GIVEN** a Docker engine that does not answer within the probe limit
- **WHEN** the operator requests verification
- **THEN** VeriTrellis reports `BLOCKED`, says that the engine did not answer in time and starts no check

### Requirement: EXE-009 Share runner settings across explicit checks

VeriTrellis SHALL accept opt-in reusable Go, pytest and JUnit XML profiles with named selectors and optional per-check timeouts while preserving existing profiles and authorization rules.

#### Scenario: EXE-009-01 Expand named checks independently

- **GIVEN** multiple named selectors under a reusable runner with one timeout override
- **WHEN** configuration is loaded
- **THEN** each check has its own selector and effective arguments, inherits the execution policy and uses its own timeout or the shared default

#### Scenario: EXE-009-02 Reject invalid reusable declarations

- **GIVEN** invalid runner options, selectors, timeouts, duplicate names, unsupported overrides or incompatible isolation
- **WHEN** configuration is loaded
- **THEN** an actionable error identifies the declaration before any project command runs

#### Scenario: EXE-009-03 Preserve legacy plans and evidence identity

- **GIVEN** existing named and custom command profiles
- **WHEN** an equivalent reusable declaration replaces a supported profile with the same check name and effective settings
- **THEN** commands, defaults and evidence matching remain equivalent for the same revision and context and changed execution settings invalidate the match

#### Scenario: EXE-009-04 Apply long Go timeouts

- **GIVEN** a reusable Go profile with a timeout of 600 seconds or more
- **WHEN** its checks are planned alone or in a group
- **THEN** the command raises the 10 minute limit of `go test` above the profile timeout, and shorter timeouts keep the same command

### Requirement: EXE-011 Approve bounded Go package runs

VeriTrellis SHALL combine compatible opted-in Go checks in approved full and changed batches only when results can be identified per case.

#### Scenario: EXE-011-01 Partition and bound exact selections

- **GIVEN** Go plans on different packages, revisions, executables, flags, environments, timeouts or isolation settings
- **WHEN** planning a batch
- **THEN** only compatible top-level selectors share a bounded escaped filter, and custom commands, subtest selectors and unsafe or oversized selections remain separate

#### Scenario: EXE-011-02 Preview and approve the selected group

- **GIVEN** compatible checks in a full or changed selection
- **WHEN** the operator previews and approves the batch
- **THEN** text and JSON show the selected cases and actual command, isolation can be requested, and a different selection or execution context invalidates approval before launch

#### Scenario: EXE-011-03 Execute with individual evidence

- **GIVEN** a revalidated local or Docker Go group
- **WHEN** the approved command completes
- **THEN** the engine launches once and records each mapping atomically with its own case outcome and gives no passing credit to missing or ambiguous output

#### Scenario: EXE-011-04 Accept informational test events

- **GIVEN** a grouped test that emits attributes or other events that decide no outcome
- **WHEN** the package run completes
- **THEN** those events change no outcome and every selected case keeps its own result
