# release-verification Specification

## Purpose

Give maintainers one evidence-backed decision on whether a release candidate is ready, compared with the previous release.

## Requirements

### Requirement: REL-001 Assess release candidates

The CLI SHALL assess a checked-out release candidate against a previous release from recorded evidence, resolving both revisions to commits and reporting scope, verified counts, regressions, failures, missing evidence, the quality gate decision and links to the supporting evidence, without running, publishing or signing anything.

#### Scenario: REL-001-01 Resolve revisions to commits

- **GIVEN** a previous release tag and a candidate tag
- **WHEN** the caller verifies the candidate from its checkout
- **THEN** the assessment names both tags with their commits, and a missing base, a base that is not an ancestor or a target other than the checkout is a command error with exit 3

#### Scenario: REL-001-02 Approve a verified candidate

- **GIVEN** a candidate whose criteria all have current passing evidence and no confirmed regression
- **WHEN** the release policy passes
- **THEN** the decision is APPROVED with exit 0, and every listed evidence record belongs to the candidate commit and links to its report anchor

#### Scenario: REL-001-03 Block approval on missing evidence

- **GIVEN** a candidate with criteria that lack current evidence, or a project without requirements
- **WHEN** no confirmed violation already rejects it
- **THEN** the decision is INCOMPLETE with exit 2 and each missing check is listed with its reason, even when a policy rule is waived

#### Scenario: REL-001-04 Reject regressions and failures

- **GIVEN** a candidate with a confirmed regression or failures that keep the verified share below the minimum
- **WHEN** the release policy is evaluated, with defaults of 100 percent verified and zero regressions for omitted rules
- **THEN** the decision is REJECTED with exit 1, the regression lists its base and candidate evidence, and an active exception waives only its own rule

#### Scenario: REL-001-05 Read only the evidence of the two revisions

- **GIVEN** a base and a candidate with automated and manual evidence, and other evidence recorded at unrelated revisions before and after them
- **WHEN** the caller verifies the candidate
- **THEN** vt reads only the evidence recorded at the base and the candidate, and the assessment and exit code equal those without the unrelated evidence

### Requirement: REL-002 Verify candidate scope and preserve assessment details

Release verification SHALL require synchronized sources for approval, report each missing check independently of failures and retain imported review provenance.

#### Scenario: REL-002-01 Detect stale imports without writing

- **WHEN** requirements or criteria have been added, edited or removed since import
- **THEN** the assessment returns INCOMPLETE with exit 2 and refresh instructions without changing the database
- **AND** applying the import allows reassessment on the same commit

#### Scenario: REL-002-02 Report mixed outcomes

- **WHEN** a criterion has a regression and a missing check
- **THEN** the missing selector and reason remain visible even with a waiver and an unwaived violation still rejects the candidate

#### Scenario: REL-002-03 Preserve imported manual reviews

- **WHEN** a signed manual review is imported and assessed
- **THEN** its author, commit, origin and anchor agree with the report and the text summary counts it as imported

### Requirement: REL-003 Distinguish release scope changes from missing evidence

Release verification SHALL list verified scope changes in text and JSON and exclude only proven scope changes from regression completeness. Standalone gates and badges SHALL use the same proof while reports retain raw evolution.

#### Scenario: REL-003-01 Verify a new criterion

- **WHEN** a passing target check belongs to a stable criterion absent from the recorded base import
- **THEN** the assessment lists ADDED with target evidence and can approve the release

#### Scenario: REL-003-02 Verify a revised criterion

- **WHEN** both executions passed and the base evidence matches the same check using the original criterion definition
- **THEN** the assessment lists REVISED with both evidence references and can approve the release

#### Scenario: REL-003-03 Keep incomplete and failing checks visible

- **WHEN** the base scope is unknown, an existing check lacks evidence, the execution context also changed or the target fails
- **THEN** the assessment retains the applicable incomplete or rejected decision

#### Scenario: REL-003-04 Require a historical definition for revision credit

- **GIVEN** a revised passing criterion with stable IDs and passing evidence at the base
- **WHEN** the original definition is available at the same path and then the document moves to a path absent at the base
- **THEN** the first assessment reports REVISED with both evidence references and the moved case remains INCOMPLETE with a comparison diagnostic
