## ADDED Requirements

### Requirement: EVD-030 Validate compact observation positions

Sequential reads SHALL enforce the same observation invariants as independent full validation.

#### Scenario: EVD-030-01 Replay changed attempts

- **WHEN** a later attempt reuses a compact template
- **THEN** shared cases retain their result ownership and invalid or inconsistent observations are rejected
