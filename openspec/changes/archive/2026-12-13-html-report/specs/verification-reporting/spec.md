## ADDED Requirements

### Requirement: RPT-002 Export a standalone HTML report

VeriTrellis SHALL render the verification report as a standalone HTML document.

#### Scenario: RPT-002-01 Render verification data safely in HTML

- **GIVEN** a project with verification evidence, a revision comparison and project-supplied text
- **WHEN** the operator runs vt report --format html
- **THEN** it renders the same states, evidence and regressions as the other report formats, escapes project text and preserves the verification database
