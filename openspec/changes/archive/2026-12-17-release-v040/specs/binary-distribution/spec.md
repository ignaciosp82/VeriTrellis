## MODIFIED Requirements

### Requirement: DST-003 Validate pull request evolution before promoting a release candidate

Before publishing a stable release that enables pull request evolution in the reusable workflow, VeriTrellis SHALL validate the official candidate in the downstream pilot and SHALL tag the stable release on the commit of the validated candidate.

#### Scenario: DST-003-01 Verify a regression and a recovery with the official candidate

- **GIVEN** a digest-verified official release candidate and JavaScript pilot pull requests that introduce and fix a regression
- **WHEN** GitHub Actions verifies the base and proposed merge revisions with the candidate
- **THEN** the regression job fails with a confirmed regression, the recovery job passes with a confirmed recovery, and both publish their summaries and evidence reports
