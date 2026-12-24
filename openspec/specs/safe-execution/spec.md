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

#### Scenario: EXE-002-04 Leave no process behind

- **GIVEN** an authorized local check that started processes of its own
- **WHEN** its timeout elapses, the operator interrupts vt or the terminal closes
- **THEN** the runner stops the check together with the processes it started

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

#### Scenario: EXE-004-02 Show control characters in the terminal

- **GIVEN** requirement text with sequences that move the cursor or erase lines
- **WHEN** vt prints it, such as in an import preview
- **THEN** each control character is written as a visible escape, and tabs, line endings and other text stay the same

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

#### Scenario: EXE-006-03 Tell a slow engine from a missing one

- **GIVEN** a Docker engine that does not answer within the probe limit
- **WHEN** the operator requests verification
- **THEN** VeriTrellis reports `BLOCKED`, says that the engine did not answer in time and starts no check

### Requirement: EXE-007 Verify all configured automated checks

VeriTrellis SHALL preview and execute all criterion checks with configured profiles through an explicitly approved batch, and SHALL run each distinct check command of the batch once while recording evidence for every criterion.

#### Scenario: EXE-007-01 Preview a full batch

- **GIVEN** imported criteria with automated, manual and missing mappings
- **WHEN** an operator previews all checks
- **THEN** the CLI lists selected checks and exclusions without recording evidence

#### Scenario: EXE-007-02 Execute an approved batch

- **GIVEN** a preview of a full batch
- **WHEN** the operator approves that unchanged plan
- **THEN** VeriTrellis records each result and returns a failing exit status if a check fails

#### Scenario: EXE-007-03 Run a shared check command once per batch

- **GIVEN** an approved batch where several criteria map to the same passing profile and several to the same failing profile
- **WHEN** the operator executes the batch twice
- **THEN** each distinct command runs once per batch, every criterion gets its own evidence record with the shared outcome, and the output reports the distinct runs

#### Scenario: EXE-007-04 Check and record a shared run together

- **GIVEN** an approved batch where several criteria share a check command and one of them changes after approval
- **WHEN** the operator executes the batch
- **THEN** VeriTrellis prepares every plan of the shared run again before its command starts, starts no command and records nothing when any of them changed, and otherwise runs the command once and records every plan of the run together with the same context as a single check

### Requirement: EXE-008 Verify the exact JUnit XML test case

VeriTrellis SHALL use JUnit XML reports written during an approved execution to normalize the outcome of the exact test case selected by the profile.

#### Scenario: EXE-008-01 Normalize JUnit XML case outcomes

- **GIVEN** JUnit XML reports from pytest, Node, Vitest, Jest, gotestsum, Maven Surefire, Gradle, PHPUnit, .NET, Minitest, RSpec, Mocha, Playwright, Bun, GoogleTest and CTest with passing, failing, erroring, skipped and flaky cases
- **WHEN** VeriTrellis evaluates a `classname::name` selector with the process exit status
- **THEN** it records passing, failing and skipped outcomes only when the case and exit status agree, and records an error otherwise

#### Scenario: EXE-008-02 Give no credit to missing or unsafe reports

- **GIVEN** no report, a missing or duplicated case, a malformed or oversized report, a DTD or a symbolic link
- **WHEN** VeriTrellis evaluates the selected case
- **THEN** it records an error and never a passing outcome

#### Scenario: EXE-008-03 Verify a JUnit case through the CLI

- **GIVEN** an approved `junit-xml` profile whose command writes its report to `{report_dir}`
- **WHEN** the operator verifies the mapped criterion before and after breaking the code
- **THEN** VeriTrellis records a pass and then a failure from fresh reports, and leaves no report in the worktree

#### Scenario: EXE-008-04 Return reports from an isolated container

- **GIVEN** a `junit-xml` profile in Docker mode whose command prints output and writes a report to `{report_dir}`
- **WHEN** the command runs in the constrained container and exits
- **THEN** `{report_dir}` resolves to a report directory outside the container worktree, only that directory reaches standard output, as an archive, the command's exit status is preserved and no report reaches the host worktree

#### Scenario: EXE-008-05 Record the JUnit element behind a failure

- **GIVEN** JUnit XML reports from pytest, Maven Surefire and PHPUnit where one case fails with a `failure` element and another with an `error` element
- **WHEN** VeriTrellis records the failed cases and the operator reads status, history and reports
- **THEN** both outcomes stay `FAILED`, each records its element as the failure kind, text output shows it as `FAILED (failure)` or `FAILED (error)` and JSON output as `failure_kind`, and evidence recorded before the kind existed still reads without one

#### Scenario: EXE-008-06 Give no credit to a test that did not run

- **GIVEN** a disabled GoogleTest or CTest case marked only by an attribute, or a Jest `test.todo` that the report lists but does not count
- **WHEN** VeriTrellis evaluates it with exit status 0
- **THEN** it records the disabled case as skipped and the todo as an error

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

### Requirement: EXE-010 Resolve mapped selectors deterministically

VeriTrellis SHALL resolve mapped selectors against opt-in reusable runner scopes, preserving explicit bindings and requiring an unambiguous selection before approval.

#### Scenario: EXE-010-01 Resolve the same check in every preview

- **GIVEN** a mapped selector covered by one compatible reusable profile in a mixed project
- **WHEN** a single, full or affected check is previewed
- **THEN** each preview identifies the same concrete profile, selector and argument vector and approved evidence remains attributable to that check

#### Scenario: EXE-010-02 Resolve overlapping scopes explicitly

- **GIVEN** multiple compatible groups for a selector
- **WHEN** the user previews that check without a choice
- **THEN** the preview blocks approval and lists sorted candidates and remediation, an explicit single choice selects one runner and existing named bindings take precedence in batches

#### Scenario: EXE-010-03 Diagnose invalid and unsupported selectors

- **GIVEN** an unsafe or malformed selector within a runner scope or an unsupported selector outside configured scopes
- **WHEN** planning checks
- **THEN** invalid matches block affected plans without executing and unsupported selectors remain visible with guidance and no generated command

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

### Requirement: EXE-012 Attribute grouped Go results to each case

VeriTrellis SHALL read the event stream of a grouped Go run once and record the outcome of each approved case from its own events, giving no passing credit that the stream and the process exit do not support.

#### Scenario: EXE-012-01 Tell the cases of a failing package apart

- **GIVEN** a completed package run with a nonzero exit where some selected cases pass, others fail or are skipped, and some have subtests
- **WHEN** VeriTrellis reads the events
- **THEN** each case gets the outcome reported for its exact package and name, a passing case stays `PASSED` beside a failed one, and subtests, other packages and unselected cases decide nothing for it

#### Scenario: EXE-012-02 Give no credit to unsupported results

- **GIVEN** a compilation error, a package failure that no selected case explains, or a missing, unfinished, duplicate, contradictory, malformed or truncated result
- **WHEN** VeriTrellis settles the group
- **THEN** a missing or unfinished case is an `ERROR` of its own, an unexplained failure leaves no case `PASSED`, and an unreliable stream makes every case an `ERROR`

#### Scenario: EXE-012-03 Record a mixed group for every mapping

- **GIVEN** an approved batch whose package run mixes outcomes and supports several criteria with one case
- **WHEN** the run completes, exceeds its timeout or is interrupted
- **THEN** a completed run records separate evidence for every mapping in one transaction and keeps it in history and reports, a timeout records `TIMEOUT` for every mapping, and an interruption records nothing

### Requirement: EXE-013 Group pytest and JUnit XML checks

VeriTrellis SHALL combine compatible checks of opted-in pytest and JUnit XML profiles in approved full and changed batches, and SHALL record each approved case from its own result in the shared report.

#### Scenario: EXE-013-01 Group only what one process can run

- **GIVEN** pytest nodes and JUnit XML cases of reusable profiles with and without grouping
- **WHEN** planning a batch
- **THEN** nodes of one file and cases of one report command share a bounded process with an unchanged execution context, different files, commands, contexts, custom profiles and oversized nodes stay separate, and an option for another runner is rejected

#### Scenario: EXE-013-02 Attribute pytest results to exact nodes

- **GIVEN** a grouped file with passing, failing, skipped and parameterized nodes, fixture errors and missing nodes
- **WHEN** the process ends
- **THEN** only the approved nodes run, each gets its own outcome, a missing or duplicate node is an `ERROR` of its own, and a collection error, an interruption, an invalid report, a shared cleanup error or an exit status that no node explains leaves no node `PASSED`

#### Scenario: EXE-013-03 Attribute JUnit XML results to exact cases

- **GIVEN** reports with passing, failing, erroring, skipped, flaky, duplicate and missing cases, and with failed cases that no check selected
- **WHEN** VeriTrellis reads them for a group
- **THEN** each approved `classname::name` gets its own outcome with its failure kind, ambiguous or flaky cases are an `ERROR`, other cases create no result, a failed case outside the group leaves no case `PASSED`, and absent or unsafe reports or an exit status that contradicts them leave every case an `ERROR`

#### Scenario: EXE-013-04 Record both runners in one batch

- **GIVEN** an approved batch with a pytest group and a JUnit XML group
- **WHEN** the operator runs it with mixed results, without a report and past its timeout
- **THEN** each group starts one process and every mapping gets its own evidence, with `TIMEOUT` for each check of a group that exceeds its limit

#### Scenario: EXE-013-05 Group checks inside a container

- **GIVEN** grouped checks in Docker mode
- **WHEN** the shared command runs in the constrained container
- **THEN** one container returns the report and each check gets the result of its own case

### Requirement: EXE-014 Resolve shared execution contexts once

VeriTrellis SHALL read an executable and query a Docker image once for all the profiles of a plan that share them, and SHALL resolve them again before each launch.

#### Scenario: EXE-014-01 Prepare many profiles with one tool

- **GIVEN** profiles that share an executable or a Docker image
- **WHEN** VeriTrellis prepares a plan, a comparison or a status
- **THEN** it reads the executable and queries the image once, each profile keeps its own arguments and settings, and the next plan notices a changed executable

#### Scenario: EXE-014-02 Block a tool that changed after approval

- **GIVEN** an approved batch
- **WHEN** its executable changes before the run
- **THEN** the run is blocked and records nothing
