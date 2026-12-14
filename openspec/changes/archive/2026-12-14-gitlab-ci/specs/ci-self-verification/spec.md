## ADDED Requirements

### Requirement: CI-006 Verify project evolution in GitLab CI

The reusable GitLab CI pipeline SHALL verify its selected revision using a checksum-verified VeriTrellis release and preserve its evidence reports.

#### Scenario: CI-006-01 Verify GitLab merge request evolution

- **GIVEN** a JavaScript merge request with a mapped test and verification outcomes at its base and proposed revision
- **WHEN** the GitLab CI job runs vt and reads the resulting evolution report
- **THEN** its trace and artifacts show the regression or recovery with evidence from both revisions, and the proposed revision determines the result

#### Scenario: CI-006-02 Select the base for the GitLab pipeline mode

- **GIVEN** a detached merge request, a merged result, a merge train, or a push pipeline
- **WHEN** the shared verification helper selects revisions
- **THEN** it uses the diff base for the detached merge request, the first parent for merged results and merge trains, and no explicit comparison base for a push
