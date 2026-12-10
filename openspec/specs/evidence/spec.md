# Evidence

## Purpose

Record verification outcomes and assess their validity for the current context (CA-004, CA-005, CA-007, CA-010, CA-015).

## Requirements

### Requirement: EVD-001 Record outcomes against a verification context

VeriTrellis SHALL retain normalized outcomes linked to the applicable criteria, revision, profile, and environment.

#### Scenario: EVD-001-01 Record a passing test

- **GIVEN** an approved mapped test on a clean Git tree
- **WHEN** the test passes
- **THEN** the evidence identifies the test, criterion, exact commit, outcome, and verification context

#### Scenario: EVD-001-02 Record a failing test

- **GIVEN** an approved mapped test on a clean Git tree
- **WHEN** the test fails
- **THEN** the evidence records the failure and the current requirement state is `FAILED`

### Requirement: EVD-002 Exclude stale evidence from current conformity

VeriTrellis SHALL treat evidence as current only when it matches the revision, criterion version, mapping, profile, and environment.

#### Scenario: EVD-002-01 Keep historical evidence after changes

- **GIVEN** a criterion verified on an earlier commit
- **WHEN** the user queries the criterion on a newer commit before rerunning verification
- **THEN** the earlier evidence remains visible in history and is excluded from current conformity

#### Scenario: EVD-002-02 Reject commit attribution for a dirty tree

- **GIVEN** uncommitted changes to the code under test
- **WHEN** the user requests verification for the current commit
- **THEN** no new result is presented as current evidence for that commit

### Requirement: EVD-003 Include manual reviews in conformity

VeriTrellis SHALL require current satisfactory evidence for every criterion before returning `VERIFIED`.

#### Scenario: EVD-003-01 Wait for manual review

- **GIVEN** passing current evidence for all automated criteria and one outstanding manual criterion
- **WHEN** the requirement is evaluated
- **THEN** the manual criterion is shown as pending and the requirement is `PARTIALLY_VERIFIED`

#### Scenario: EVD-003-02 Complete manual review

- **GIVEN** a pending manual criterion and all other criteria satisfied with no blocking issues
- **WHEN** the user records an authorized satisfactory review with `vt evidence add-manual`
- **THEN** the review stores its author, date, description, and context and the requirement becomes `VERIFIED`

### Requirement: EVD-004 Evaluate states deterministically

VeriTrellis SHALL return the same states and metrics for identical verification contexts and normalized inputs.

#### Scenario: EVD-004-01 Preserve failure precedence

- **GIVEN** a requirement with one current failed check and another blocked check
- **WHEN** the same inputs are evaluated in different orders
- **THEN** each evaluation returns `FAILED` and preserves both individual outcomes

### Requirement: EVD-005 Display historical evidence

`vt requirement <id>` SHALL display recorded generic check evidence with its criterion and analyzed commit.

#### Scenario: EVD-005-01 Inspect an approved result

- **GIVEN** a mapped criterion with an approved generic check on a clean Git revision
- **WHEN** the check completes and the user queries the requirement
- **THEN** the CLI displays the normalized outcome, selector, and analyzed commit as historical evidence

### Requirement: EVD-006 Report current conformity

`vt status` SHALL summarize criterion and requirement states from evidence matching the current verification plan.

#### Scenario: EVD-006-01 Report mixed verification

- **GIVEN** a requirement with one criterion supported by a current pass and another criterion without current evidence
- **WHEN** the user runs `vt status`
- **THEN** the requirement is `PARTIALLY_VERIFIED` and the summary identifies the verified and pending criteria

#### Scenario: EVD-006-02 Exclude a pass after a revision change

- **GIVEN** a criterion verified at a previous commit with no evidence at the current commit
- **WHEN** the user runs `vt status --format json`
- **THEN** the criterion is pending and the previous pass is excluded from verified metrics

#### Scenario: EVD-006-03 Prefer the latest matching outcome

- **GIVEN** a pass followed by a failure for the same check and current verification plan
- **WHEN** the user queries status
- **THEN** the current failure is reflected in the requirement state

### Requirement: EVD-007 Record revision-bound manual reviews

VeriTrellis SHALL store the author, description, outcome, and timestamp of an explicit review of a configured manual criterion on a clean Git revision.

#### Scenario: EVD-007-01 Record a manual review

- **GIVEN** a criterion configured with `manual: true` and an initialized, clean Git worktree
- **WHEN** the operator runs `vt evidence add-manual` with the requirement, criterion, author, description, and result
- **THEN** the CLI records a review for the current commit and exposes it in the criterion's history

#### Scenario: EVD-007-02 Reject a manual review of an automated criterion

- **GIVEN** a criterion configured with automated test links
- **WHEN** the operator attempts to register a manual review for it
- **THEN** the CLI rejects the review without writing evidence

#### Scenario: EVD-007-03 Supersede an earlier review

- **GIVEN** a satisfactory manual review followed by an unsatisfactory review for the same criterion and context
- **WHEN** the operator queries status
- **THEN** the criterion is `FAILED` and both reviews remain visible in its history
