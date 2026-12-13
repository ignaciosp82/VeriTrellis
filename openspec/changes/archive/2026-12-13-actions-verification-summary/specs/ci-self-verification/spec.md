## ADDED Requirements

### Requirement: CI-004 Summarize verification in GitHub Actions

CI SHALL present batch outcomes and exclusions in the job summary and retain HTML and JSON reports when verification evidence is available.

#### Scenario: CI-004-01 Summarize evidence and incomplete verification

- **GIVEN** a selected batch and its current evidence
- **WHEN** self-verification completes
- **THEN** the summary distinguishes passing, nonpassing, excluded and missing results, and CI fails when selected evidence is missing or nonpassing
