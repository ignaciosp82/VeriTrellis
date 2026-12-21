## ADDED Requirements

### Requirement: EVD-011 Preserve historical scope and comparable outcomes

VeriTrellis SHALL preserve historical evidence and distinguish missing context from comparable observations.

#### Scenario: EVD-011-01 Require decisive transitions

- **WHEN** adjacent revisions include a gap, partial coverage, timeout, error or skipped attempt
- **THEN** only transitions between verified and failed count as regressions or recoveries in the CLI, HTML and MCP

#### Scenario: EVD-011-02 Record empty scope

- **WHEN** all requirements are retired and later restored
- **THEN** the empty import has zero requirements and the trend shows removals and additions

#### Scenario: EVD-011-03 Export historical records after retirement

- **WHEN** a requirement or criterion is retired after verification
- **THEN** exporting its original revision preserves stable identifiers and evidence context through a signed round trip

#### Scenario: EVD-011-04 Enforce symmetric bundle limits

- **WHEN** an export exceeds 32 MiB per entry or 64 MiB per archive
- **THEN** it fails before publication and exact boundary sizes are allowed

#### Scenario: EVD-011-05 Exclude unknown contexts

- **WHEN** historical imported attempts lack a strict execution context
- **THEN** they remain accessible in history without contributing to flaky classifications

#### Scenario: EVD-011-06 Validate configured thresholds

- **WHEN** quality.minimum_attempts is supplied
- **THEN** only values from 2 through 1000 are accepted and omission defaults to 5
