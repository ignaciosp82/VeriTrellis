## ADDED Requirements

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
