## ADDED Requirements

### Requirement: RPT-004 Summarize requirement evolution between revisions

`vt report` SHALL summarize verification changes grouped by requirement between its resolved base and head in Markdown, JSON and HTML, with references to the supporting evidence in the same report.

#### Scenario: RPT-004-01 Trace regressions and recoveries to evidence

- **GIVEN** two revisions with comparable automated checks and manual reviews that changed outcomes
- **WHEN** the operator generates the three report formats
- **THEN** each format identifies the same regressions and recoveries by requirement and criterion and links the base and head outcomes to their records

#### Scenario: RPT-004-02 Distinguish missing or incompatible evidence

- **GIVEN** checks or reviews with missing, incomparable or inconclusive evidence, or a revision comparison that is unavailable
- **WHEN** the operator generates a report
- **THEN** the report explains the evidence gap or unavailable comparison without treating it as a confirmed regression or recovery
