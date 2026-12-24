## MODIFIED Requirements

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
