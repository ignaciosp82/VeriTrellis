## ADDED Requirements

### Requirement: EVD-048 Validate benchmark evidence before measuring reads

The history benchmark SHALL verify the deterministic automated and manual evidence fields across all seeded criteria before reporting timings.

#### Scenario: EVD-048-01 Detect fixture drift

- **WHEN** a seeded selector, exit code or timestamp changes outside the sampled CLI response
- **THEN** reject the fixture even if row counts and outcomes still match
