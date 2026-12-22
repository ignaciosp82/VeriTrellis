## ADDED Requirements

### Requirement: BDG-004 Show the mutation score

The CLI SHALL summarize the current mutation reports of the revision in a mutation badge, counting each mutated file or directory once.

#### Scenario: BDG-004-01 Classify the mutated targets

- **GIVEN** targets with passing, failing, inconclusive, stale or missing mutation reports, some mapped to several criteria
- **WHEN** the report summarizes them
- **THEN** each target counts once with its worst state, and the badge is red with the score if any current report is below the minimum, green with the score only when every target has a current passing report, and grey otherwise

#### Scenario: BDG-004-02 Follow recorded mutation evidence

- **GIVEN** a project that records mutation reports for several targets across revisions
- **WHEN** the caller exports badges after each verification
- **THEN** the mutation badge and the JSON report agree on the score, and reports of an earlier revision do not count
