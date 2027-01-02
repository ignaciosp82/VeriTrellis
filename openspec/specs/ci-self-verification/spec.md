# ci-self-verification Specification

## Purpose

Verify the current VeriTrellis specifications in CI using configured profiles and retain revision-bound evidence.

## Requirements

### Requirement: CI-001 Verify VeriTrellis with its own CLI

VeriTrellis CI SHALL verify the configured automated checks on an isolated Git revision and retain the evidence report.

#### Scenario: CI-001-01 Select configured checks and disclose exclusions

- **GIVEN** imported scenarios with automated and manual mappings
- **WHEN** CI builds the verification plan
- **THEN** configured automated checks are selected and manual or unconfigured checks are reported separately

### Requirement: CI-002 Verify the Docker isolation boundary in CI

CI SHALL execute the Docker isolation example through vt using a digest-pinned image and retain passing evidence on the snapshot revision.

#### Scenario: CI-002-01 Execute the isolation check in a real Docker engine

- **GIVEN** a Linux Docker engine with the pinned image available
- **WHEN** CI previews and approves the plan for EXE-006-01
- **THEN** the criterion is VERIFIED with current passing evidence and the container's temporary output is absent from the host project

### Requirement: CI-003 Reuse the full batch command in CI

CI SHALL use the public full-batch command to verify the configured checks and validate their current passing evidence.

#### Scenario: CI-003-01 Record evidence from the batch

- **GIVEN** the self-verification Git snapshot
- **WHEN** CI previews and approves the full batch
- **THEN** each selected check has current passing evidence in the resulting report

### Requirement: CI-004 Summarize verification in GitHub Actions

CI SHALL present batch outcomes and exclusions in the job summary and retain HTML and JSON reports when verification evidence is available.

#### Scenario: CI-004-01 Summarize evidence and incomplete verification

- **GIVEN** a selected batch and its current evidence
- **WHEN** self-verification completes
- **THEN** the summary distinguishes passing, nonpassing, excluded and missing results, and CI fails when selected evidence is missing or nonpassing

### Requirement: CI-005 Summarize verification evolution for a pull request

The reusable GitHub Actions workflow SHALL summarize the results of comparing the pull request base with its proposed merge revision using `vt report` and link to the full report artifact.

#### Scenario: CI-005-01 Distinguish a regression from a recovery

- **GIVEN** a JavaScript project with a mapped test and a pull request that changes its outcome
- **WHEN** CI verifies the base and proposed merge revision and generates the report
- **THEN** the summary shows the affected requirements and whether the outcome regressed or recovered, links the retained reports, and the proposed revision determines the check result, with the job result, gate decision and gate badge in agreement

#### Scenario: CI-005-02 Explain unavailable evidence

- **GIVEN** missing or incomparable evidence or a report without a revision comparison
- **WHEN** CI generates the summary
- **THEN** it discloses the gap without asserting a regression or recovery and preserves available verification artifacts

### Requirement: CI-006 Verify project evolution in GitLab CI

The reusable GitLab CI pipeline SHALL verify its selected revision using a checksum-verified VeriTrellis release and preserve its evidence reports.

#### Scenario: CI-006-01 Verify GitLab merge request evolution

- **GIVEN** a JavaScript merge request with a mapped test and verification outcomes at its base and proposed revision
- **WHEN** the GitLab CI job runs vt and reads the resulting evolution report
- **THEN** its trace and artifacts show the regression or recovery with evidence from both revisions, and the proposed revision determines the result, with the job result, gate decision and gate badge in agreement

#### Scenario: CI-006-02 Select the base for the GitLab pipeline mode

- **GIVEN** a detached merge request, a merged result, a merge train, or a push pipeline
- **WHEN** the shared verification helper selects revisions
- **THEN** it uses the diff base for the detached merge request, the first parent for merged results, merge trains and pushes, and no base when the revision has no parent

### Requirement: CI-007 Detect gaps in project self-verification

The main self-verification job SHALL distinguish passing checks from verified criteria and fail on unreviewed gaps.

#### Scenario: CI-007-01 Detect coverage drift

- **WHEN** a criterion becomes pending outside the reviewed inventory, fails, or a gap is resolved
- **THEN** the job requires a correction and reports the affected IDs

#### Scenario: CI-007-02 Show full coverage

- **WHEN** selected checks pass with reviewed gaps
- **THEN** the summary shows the verified and total criterion counts separately from the check count

### Requirement: CI-008 Replay isolation in the main verification plan

The main plan SHALL exercise the Docker boundary on a fresh snapshot and reject missing current evidence.

#### Scenario: CI-008-01 Require a successful isolation replay

- **WHEN** the main plan runs its isolation probe
- **THEN** the probe checks the approved Docker selector, current passing evidence and absence of container output on the host

### Requirement: CI-009 Compare self-verification snapshots

When CI supplies a source parent, self-verification SHALL verify the base and head in one database and identify their source commits.

#### Scenario: CI-009-01 Report the source comparison

- **WHEN** the main job verifies a source revision with a parent
- **THEN** its report contains both snapshot revisions and evidence for shared checks, and the job records both source commits

#### Scenario: CI-009-02 Compare across the configuration rename

- **GIVEN** a parent that keeps the self-verification configuration in `specs/` or in `verification/`
- **WHEN** the main job compares it with the proposed revision
- **THEN** both snapshots use the same configuration path and every check keeps the comparison it had before the rename

### Requirement: CI-010 Gate the downstream CI templates

The reusable GitHub Actions and GitLab CI templates SHALL evaluate the committed quality policy with `vt gate`, generate `vt badges` for the same revisions, retain the gate decision and badges with the other evidence, and pass the job only when the gate passes.

#### Scenario: CI-010-01 Agree on the decision across the job, gate and badge

- **GIVEN** the JavaScript template with its release policy
- **WHEN** its helper verifies a passing change, a regression, a recovery, a push, a revision whose baseline was not verified and a first commit
- **THEN** the job succeeds only when the gate passes, and the job result, the gate JSON and the gate badge show the same decision: PASSED, FAILED or INDETERMINATE
- **AND** local default reports stay outside the worktree and local baseline verification preserves the original branch or detached commit
- **AND** repeated local runs keep separate artifacts and the default summary selects the latest run for HEAD
- **AND** a local summary rejects an interrupted or inconsistent latest run without reporting an earlier decision
- **AND** simultaneous local verifications reserve distinct report directories before announcing them and the highest reserved run number determines the latest run

### Requirement: CI-011 Verify Go checks with grouped reusable profiles

Self-verification SHALL resolve the mapped Go tests of its packages through reusable profiles that group each package, and SHALL keep the coverage, individual outcomes and parent comparison of the profiles they replace.

#### Scenario: CI-011-01 Add a Go check with only a mapping

- **GIVEN** the mapped Go tests of the command and internal packages
- **WHEN** self-verification plans the full batch
- **THEN** exactly one reusable group covers each test, no standalone Go profile remains, and only checks with their own timeout are named

#### Scenario: CI-011-02 Compare with a parent from before the migration

- **GIVEN** a parent whose Go checks use standalone profiles
- **WHEN** the main job compares it with a migrated revision
- **THEN** the parent runs its own code, requirements and mappings with the proposed profiles, so shared checks keep their base evidence, and later parents use their own profiles

### Requirement: CI-012 Compare grouped and standalone runs

CI SHALL verify on Linux, macOS and Windows that grouped runs give each check the same result as standalone profiles, and SHALL keep a reproducible benchmark of both layouts.

#### Scenario: CI-012-01 Keep each result when checks share a process

- **GIVEN** Go, pytest and JUnit XML checks that pass, fail and skip, with one check whose timeout keeps it out of its group
- **WHEN** the same selection runs with standalone profiles, with groups and with `--isolated`
- **THEN** every check gets its expected result in the three runs, the groups start fewer processes, and the comparison between layouts keeps the earlier evidence without regressions or fixes

#### Scenario: CI-012-02 Keep approvals specific to a layout and commit

- **GIVEN** approvals of the standalone, grouped and isolated plans
- **WHEN** one is used for another plan or after a new commit
- **THEN** the run is blocked before launch, a single check never joins a group, and a changed run verifies only the checks of the changed package

### Requirement: CI-013 Compare benchmark runs

CI SHALL publish advisory comparisons for grouping and SQLite history with runner metadata and observed variation.

#### Scenario: CI-013-01 Classify measurements

- **WHEN** measurements are stable, slower beyond noise, missing or incompatible
- **THEN** report stable, regression or inconclusive results without blocking delivery on timing

#### Scenario: CI-013-02 Preserve functional failures

- **WHEN** a benchmark fails its functional checks
- **THEN** the job fails without publishing a successful report

### Requirement: CI-014 Compare SQLite storage layouts

The opt-in history experiment SHALL compare identical logical data on temporary databases and record time, memory and storage costs.

#### Scenario: CI-014-01 Reject invalid layout comparisons

- **WHEN** a candidate violates database integrity or changes history
- **THEN** the comparison fails before reporting performance results

### Requirement: CI-015 Isolate the native history prototype

The opt-in native experiment SHALL use disposable databases distinct from production and preserve evidence identity, ordering and atomicity.

#### Scenario: CI-015-01 Exercise native writers

- **WHEN** grouped writes and signed imports use the short history key
- **THEN** IDs remain unique, repeats retain attribution and failed writes leave no partial evidence
