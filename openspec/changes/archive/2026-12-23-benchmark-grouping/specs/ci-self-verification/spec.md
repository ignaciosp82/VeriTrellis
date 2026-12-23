## ADDED Requirements

### Requirement: CI-012 Compare grouped and standalone runs

CI SHALL verify on Linux, macOS and Windows that grouped runs give each check the same result as standalone profiles, and SHALL keep a reproducible benchmark of both layouts.

#### Scenario: CI-012-01 Keep each result when checks share a process

- **GIVEN** Go, pytest and JUnit XML checks that pass, fail and skip, with one check whose timeout keeps it out of its group
- **WHEN** the same selection runs with standalone profiles, with groups and with `--isolated`
- **THEN** every check gets its expected result in the three runs, the groups start fewer processes, and the comparison between layouts keeps the earlier evidence without regressions or fixes

#### Scenario: CI-012-02 Keep approvals specific to a layout and commit

- **GIVEN** approvals of the standalone, grouped and isolated plans
- **WHEN** one is used for another plan or after a new commit
- **THEN** the run is blocked before launch, a single check never joins a group, and a changed run verifies only the checks of the changed package
