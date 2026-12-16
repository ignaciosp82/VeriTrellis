## ADDED Requirements

### Requirement: RPT-007 Explain verified criteria and imported content

Reports SHALL preserve descriptions and distinguish criterion counts from evidence counts.

#### Scenario: RPT-007-01 Account for overlapping support

- **WHEN** current passing direct tests and recorded checks support the same verified criterion
- **THEN** the summary counts it once in the overlap and the dashboard groups it separately using verified criteria as the denominator

#### Scenario: RPT-007-02 Show imported descriptions

- **WHEN** an imported requirement has a description and no explicit criteria
- **THEN** JSON, Markdown and HTML retain its description and the requirements view allows searching for it
