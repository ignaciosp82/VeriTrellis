## ADDED Requirements

### Requirement: EVD-009 Track verification across revisions

`vt history --trend` SHALL summarize the recorded verification of each requirement along the first-parent ancestry of HEAD, without executing checks or changing the database.

#### Scenario: EVD-009-01 Show a regression and a recovery

- **GIVEN** a check that passed on one commit, failed on the next and passed again on the third
- **WHEN** the user runs `vt history --trend`
- **THEN** the trend lists the three revisions oldest first with verified over total, one regression on the second and one recovery on the third

#### Scenario: EVD-009-02 Show missing evidence as a gap

- **GIVEN** a commit without recorded evidence between two verified commits
- **WHEN** the user runs `vt history --trend`
- **THEN** that revision is marked as a gap and no regression or recovery is inferred across it

#### Scenario: EVD-009-03 Count each check once per revision

- **GIVEN** several attempts of the same check on one commit
- **WHEN** the user runs `vt history --trend --format json`
- **THEN** only the latest attempt decides the state, counts do not grow, and the deciding evidence ID is listed

#### Scenario: EVD-009-04 Track scope changes

- **GIVEN** a requirement imported on a later commit
- **WHEN** the user runs `vt history --trend`
- **THEN** that revision lists the requirement as added and its total includes it, while earlier revisions do not
