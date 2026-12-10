## ADDED Requirements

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
