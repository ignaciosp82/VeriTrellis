## MODIFIED Requirements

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

#### Scenario: EVD-001-03 Agree with the user's Git status

- **GIVEN** a user whose Git settings ignore a file, convert line endings or trust a directory
- **WHEN** vt checks that the worktree is clean
- **THEN** it applies those settings and no other user setting, and an unclean worktree is reported with the names of its files

#### Scenario: EVD-001-04 Read evidence after an interrupted write

- **GIVEN** a database whose last write was cut off
- **WHEN** a command reads it
- **THEN** the command sees the last complete state
