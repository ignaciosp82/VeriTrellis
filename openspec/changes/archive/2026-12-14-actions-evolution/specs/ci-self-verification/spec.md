## ADDED Requirements

### Requirement: CI-005 Summarize verification evolution for a pull request

The reusable GitHub Actions workflow SHALL summarize the results of comparing the pull request base with its proposed merge revision using `vt report` and link to the full report artifact.

#### Scenario: CI-005-01 Distinguish a regression from a recovery

- **GIVEN** a JavaScript project with a mapped test and a pull request that changes its outcome
- **WHEN** CI verifies the base and proposed merge revision and generates the report
- **THEN** the summary shows the affected requirements and whether the outcome regressed or recovered, links the retained reports, and the proposed revision determines the check result

#### Scenario: CI-005-02 Explain unavailable evidence

- **GIVEN** missing or incomparable evidence or a report without a revision comparison
- **WHEN** CI generates the summary
- **THEN** it discloses the gap without asserting a regression or recovery and preserves available verification artifacts
