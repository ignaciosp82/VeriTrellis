## MODIFIED Requirements

### Requirement: EVD-010 Detect unreliable checks

`vt history --flaky` SHALL group recorded attempts of active criteria by check, revision and execution context, flag a group with both passing and failing attempts as flaky once it has `quality.minimum_attempts` passing or failing attempts, list the evidence behind each flag, and report timeouts and execution errors separately, without executing checks or changing the database.

#### Scenario: EVD-010-05 Read attempts only for listed checks

- **GIVEN** a long history where most groups are consistent and a few are flaky or have execution errors
- **WHEN** the user runs `vt history --flaky` without `--all`
- **THEN** every group is counted from aggregated outcomes, attempts are read only for the listed groups, and the listed checks, their order, counts and evidence IDs equal those of `--all` restricted to the listed groups
