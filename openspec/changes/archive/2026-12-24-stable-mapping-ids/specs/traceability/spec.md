## MODIFIED Requirements

### Requirement: TRC-002 Link tests to individual criteria

VeriTrellis SHALL resolve explicit criterion mappings to runner test identifiers for automated verification.

#### Scenario: TRC-002-01 Preserve a mapping when a scenario is renamed

- **GIVEN** an imported scenario mapped to a test by its stable identifier
- **WHEN** the scenario title changes and the source is reimported with the same identifier
- **THEN** the mapping still resolves to the same criterion and test

#### Scenario: TRC-002-02 Keep criterion coverage explicit

- **GIVEN** a passing test linked at requirement level only
- **WHEN** the requirement is evaluated
- **THEN** the test appears in traceability and the automated criterion remains unverified

#### Scenario: TRC-002-03 Map requirements and scenarios without an ID

- **GIVEN** a requirement and a scenario whose headings have no ID, and two databases that imported them in a different order
- **WHEN** a mapping names them by source file and heading, and by scenario heading
- **THEN** both databases link the test to the same scenario, and a mapping that uses the `local:` number of one database is rejected
