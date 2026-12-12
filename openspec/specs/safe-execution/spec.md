# Safe Execution

## Purpose

Plan and run authorized project checks under the configured execution policy (CA-009, CA-017).

## Requirements

### Requirement: EXE-001 Keep discovery and preview inert

Scanning, importing and verification previews SHALL avoid launching project commands.

#### Scenario: EXE-001-01 Treat commands in source files as data

- **GIVEN** a source file containing a shell command
- **WHEN** the user scans, imports, and verifies the project
- **THEN** the command from the source file is never executed

#### Scenario: EXE-001-02 Preview verification

- **GIVEN** a configured runner that would create a file if invoked
- **WHEN** the user runs `vt verify --dry-run`
- **THEN** the plan is displayed, the file is absent, and no new verification evidence is written

### Requirement: EXE-002 Enforce profile authorization and isolation

VeriTrellis SHALL start a check only when its profile is authorized and all required execution controls can be applied.

#### Scenario: EXE-002-01 Block an unapproved profile

- **GIVEN** a configured profile with no local approval
- **WHEN** verification selects that profile
- **THEN** the result is `BLOCKED` and no project process is started

#### Scenario: EXE-002-02 Block unavailable isolation

- **GIVEN** an approved profile that requires isolation unavailable in the environment
- **WHEN** verification selects that profile
- **THEN** the result is `BLOCKED` and the command is not run locally

#### Scenario: EXE-002-03 Enforce the execution timeout

- **GIVEN** an authorized check that exceeds its configured time limit
- **WHEN** the timeout elapses
- **THEN** the runner stops the check and records `TIMEOUT`

### Requirement: EXE-003 Normalize checks across project languages

VeriTrellis SHALL normalize pytest case results and authorized generic command results for the same verification engine.

#### Scenario: EXE-003-01 Record individual pytest cases

- **GIVEN** two mapped pytest cases with distinct outcomes
- **WHEN** the runner executes them
- **THEN** each case has its own normalized result

#### Scenario: EXE-003-02 Verify a non-Python project

- **GIVEN** an authorized generic profile in a non-Python project mapped to a criterion
- **WHEN** the command succeeds
- **THEN** the engine records a passing result for the mapped check without creating results for unreported test cases

### Requirement: EXE-004 Approve a concrete execution plan

`vt verify` SHALL require approval of the exact execution plan before launching a trusted local check.

#### Scenario: EXE-004-01 Reject a stale plan approval

- **GIVEN** a digest from a dry run and a different clean revision at execution time
- **WHEN** the user supplies the earlier digest to `vt verify`
- **THEN** the CLI refuses approval and starts no test process

### Requirement: EXE-005 Verify the exact pytest node

VeriTrellis SHALL use structured pytest results for the exact node selected by an approved pytest profile.

#### Scenario: EXE-005-01 Normalize pytest case outcomes

- **GIVEN** approved pytest profiles selecting an exact parameterized case, a failing case, a skipped case, a fixture error and a missing case
- **WHEN** the operator verifies the mapped criteria
- **THEN** the CLI records passing, failing, skipped and error outcomes for the corresponding checks, and gives no passing credit to a missing case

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

### Requirement: EXE-007 Verify all configured automated checks

VeriTrellis SHALL preview and execute all criterion checks with configured profiles through an explicitly approved batch.

#### Scenario: EXE-007-01 Preview a full batch

- **GIVEN** imported criteria with automated, manual and missing mappings
- **WHEN** an operator previews all checks
- **THEN** the CLI lists selected checks and exclusions without recording evidence

#### Scenario: EXE-007-02 Execute an approved batch

- **GIVEN** a preview of a full batch
- **WHEN** the operator approves that unchanged plan
- **THEN** VeriTrellis records each result and returns a failing exit status if a check fails
