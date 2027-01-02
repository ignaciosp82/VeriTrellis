## MODIFIED Requirements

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
