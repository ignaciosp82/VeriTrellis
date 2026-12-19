## MODIFIED Requirements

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

## ADDED Requirements

### Requirement: CI-010 Gate the downstream CI templates

The reusable GitHub Actions and GitLab CI templates SHALL evaluate the committed quality policy with `vt gate`, generate `vt badges` for the same revisions, retain the gate decision and badges with the other evidence, and pass the job only when the gate passes.

#### Scenario: CI-010-01 Agree on the decision across the job, gate and badge

- **GIVEN** the JavaScript template with its release policy
- **WHEN** its helper verifies a passing change, a regression, a recovery, a push, a revision whose baseline was not verified and a first commit
- **THEN** the job succeeds only when the gate passes, and the job result, the gate JSON and the gate badge show the same decision: PASSED, FAILED or INDETERMINATE
