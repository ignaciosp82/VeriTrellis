## ADDED Requirements

### Requirement: TRC-003 Query configured test mappings

`vt requirement <id>` SHALL display each imported criterion's configured test identifiers and the files that declare those links.

#### Scenario: TRC-003-01 Display a scenario's mapped test

- **GIVEN** an imported scenario and a YAML mapping configured for its ID
- **WHEN** the user inspects the requirement with `vt requirement <id>`
- **THEN** the CLI shows the scenario and its test identifier and mapping source without running the test

#### Scenario: TRC-003-02 Report an unknown criterion ID

- **GIVEN** a mapping for the queried requirement that references an unknown criterion
- **WHEN** the user inspects the requirement
- **THEN** the CLI reports the invalid ID and the mapping file
