## ADDED Requirements

### Requirement: EVD-005 Display historical evidence

`vt requirement <id>` SHALL display recorded generic check evidence with its criterion and analyzed commit.

#### Scenario: EVD-005-01 Inspect an approved result

- **GIVEN** a mapped criterion with an approved generic check on a clean Git revision
- **WHEN** the check completes and the user queries the requirement
- **THEN** the CLI displays the normalized outcome, selector, and analyzed commit as historical evidence
