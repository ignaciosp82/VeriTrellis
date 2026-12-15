## ADDED Requirements

### Requirement: RPT-005 Explore a standalone verification report

The HTML export SHALL offer offline summary, requirement and evidence views with combined search and filters, expandable details, CSV and JSON downloads and optional separate CI pilot results.

#### Scenario: RPT-005-01 Explore recorded evidence safely

- **WHEN** a report contains project text, manual or automated evidence and pending criteria
- **THEN** the dashboard uses the report data, project text stays inert and full evidence anchors remain available without scripts

#### Scenario: RPT-005-02 Separate optional pilot outcomes

- **WHEN** the operator supplies CI pilot data
- **THEN** the HTML includes those outcomes separately and preserves the project's original counts
