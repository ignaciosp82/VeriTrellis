## ADDED Requirements

### Requirement: EVD-010 Detect unreliable checks

`vt history --flaky` SHALL group recorded attempts of active criteria by check, revision and execution context, flag a group with both passing and failing attempts as flaky once it has `quality.minimum_attempts` passing or failing attempts, list the evidence behind each flag, and report timeouts and execution errors separately, without executing checks or changing the database.

#### Scenario: EVD-010-01 Flag a mixed sequence with enough attempts

- **GIVEN** `quality.minimum_attempts = 3` and a check that passed, failed and passed on one commit in one context
- **WHEN** the user runs `vt history --flaky`
- **THEN** the check is `FLAKY` with two passes and one failure, and its three evidence IDs are listed in recording order

#### Scenario: EVD-010-02 Do not flag stable or undersampled checks

- **GIVEN** a check that passed three times and a mixed check with only two attempts
- **WHEN** the user runs `vt history --flaky`
- **THEN** the stable check is only counted as `CONSISTENT`, the mixed check is `UNCONFIRMED`, and a minimum below 2 is rejected

#### Scenario: EVD-010-03 Show execution errors separately

- **GIVEN** a check that timed out on every attempt
- **WHEN** the user runs `vt history --flaky`
- **THEN** the check is not flagged, has no outcome, and is listed under execution errors with its timeouts

#### Scenario: EVD-010-04 Split observations after a context change

- **GIVEN** a check that passed twice and then failed twice on the same commit after its execution environment changed
- **WHEN** the user runs `vt history --flaky --all`
- **THEN** the attempts form two consistent groups with different contexts, each reporting two contexts, and neither is flagged
