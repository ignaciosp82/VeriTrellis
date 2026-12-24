## MODIFIED Requirements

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

#### Scenario: EXE-002-04 Leave no process behind

- **GIVEN** an authorized local check that started processes of its own
- **WHEN** its timeout elapses, the operator interrupts vt or the terminal closes
- **THEN** the runner stops the check together with the processes it started

### Requirement: EXE-004 Approve a concrete execution plan

`vt verify` SHALL require approval of the exact execution plan before launching a trusted local check.

#### Scenario: EXE-004-01 Reject a stale plan approval

- **GIVEN** a digest from a dry run and a different clean revision at execution time
- **WHEN** the user supplies the earlier digest to `vt verify`
- **THEN** the CLI refuses approval and starts no test process

#### Scenario: EXE-004-02 Show control characters in the terminal

- **GIVEN** requirement text with sequences that move the cursor or erase lines
- **WHEN** vt prints it, such as in an import preview
- **THEN** each control character is written as a visible escape, and tabs, line endings and other text stay the same
