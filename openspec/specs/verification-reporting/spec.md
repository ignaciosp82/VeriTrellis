# verification-reporting Specification

## Purpose

Export traceable verification summaries for people and automated consumers.

## Requirements

### Requirement: RPT-001 Export verification reports

`vt report` SHALL render Markdown and JSON using one normalized view of requirement states, verification evidence and revision comparisons.

#### Scenario: RPT-001-01 Report the same regression and evidence in both formats

- **GIVEN** a mapped check that passes on the base, fails on the current revision, and has evidence for both outcomes
- **WHEN** the operator generates Markdown and JSON reports
- **THEN** both formats report the failed requirement, the current and historical evidence, and the same confirmed regression without modifying verification state

#### Scenario: RPT-001-02 Report status with no comparison base

- **GIVEN** an initialized project with imported requirements and no parent commit or configured comparison base
- **WHEN** the operator generates its report
- **THEN** the report shows the current status and explains why a regression comparison is unavailable

### Requirement: RPT-002 Export a standalone HTML report

VeriTrellis SHALL render the verification report as a standalone HTML document.

#### Scenario: RPT-002-01 Render verification data safely in HTML

- **GIVEN** a project with verification evidence, a revision comparison and project-supplied text
- **WHEN** the operator runs vt report --format html
- **THEN** it renders the same states, evidence and regressions as the other report formats, escapes project text and preserves the verification database
