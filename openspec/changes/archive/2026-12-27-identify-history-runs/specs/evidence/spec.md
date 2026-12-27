## ADDED Requirements

### Requirement: EVD-013 Identify individual history invocations

The internal history model SHALL assign a fresh project-scoped ID per invocation and preserve its scope, ordered selection, start, end, attempt number and completion independently of observed outcomes.

#### Scenario: EVD-013-01 Retry the same revision

- **WHEN** an invocation and two retries use the same scope and selection
- **THEN** all three identities survive even with identical timestamps and failed results do not imply interruption

#### Scenario: EVD-013-02 Replay an immutable run

- **WHEN** a terminal run is delivered again with the same project, ID and facts
- **THEN** the graph retains exactly one copy and rejects changed facts without overwriting it

#### Scenario: EVD-013-03 Reject invalid run metadata

- **WHEN** a run has the wrong project, missing identity, invalid attempt, invalid timing or inconsistent selection
- **THEN** admission fails without changing existing runs
