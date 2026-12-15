## ADDED Requirements

### Requirement: RPT-006 Classify verification evidence

Reports SHALL distinguish evidence type, origin, method and freshness without changing verification outcomes.

#### Scenario: RPT-006-01 Preserve evidence provenance

- **WHEN** a configured check records evidence and the project is reopened
- **THEN** the report retains the original classification and leaves unknown provenance unclassified

#### Scenario: RPT-006-02 Count criterion support

- **WHEN** a report includes direct tests, receipt checks, historical evidence and manual reviews
- **THEN** it counts verified criteria supported by current passing direct tests and those supported by external or manual evidence once per metric

#### Scenario: RPT-006-03 Explore classifications

- **WHEN** the HTML report opens
- **THEN** it displays the project name, coverage and distribution, and allows combined type, origin, method and freshness filters with CSV export
