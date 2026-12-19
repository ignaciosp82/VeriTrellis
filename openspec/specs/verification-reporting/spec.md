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

### Requirement: RPT-003 Query requirement verification history

`vt history [--format text|json] <requirement-id>` SHALL present the requirement's recorded verification evidence as a deterministic, oldest-first timeline without modifying verification state.

#### Scenario: RPT-003-01 Follow check outcomes across attempts

- **GIVEN** an imported requirement with passing, failing, and recovered automated check attempts across revisions and retries, and recorded manual reviews
- **WHEN** the operator queries its history in text and JSON
- **THEN** both formats show each evidence ID, criterion, kind, timestamp, revision, result, check profile and selector or reviewer, and the previous recorded result for the same check or manual criterion even if current mappings have changed

#### Scenario: RPT-003-02 Query a requirement before verification

- **GIVEN** an imported requirement without evidence
- **WHEN** the operator queries its verification history
- **THEN** the command succeeds and reports an empty history, and querying an unknown requirement produces an error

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

### Requirement: RPT-005 Explore a standalone verification report

The HTML export SHALL offer offline summary, requirement and evidence views with combined search and filters, expandable details, CSV and JSON downloads and optional separate CI pilot results.

#### Scenario: RPT-005-01 Explore recorded evidence safely

- **WHEN** a report contains project text, manual or automated evidence and pending criteria
- **THEN** the dashboard uses the report data, project text stays inert and full evidence anchors remain available without scripts

#### Scenario: RPT-005-02 Separate optional pilot outcomes

- **WHEN** the operator supplies CI pilot data
- **THEN** the HTML includes those outcomes separately and preserves the project's original counts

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

### Requirement: RPT-007 Explain verified criteria and imported content

Reports SHALL preserve descriptions and distinguish criterion counts from evidence counts.

#### Scenario: RPT-007-01 Account for overlapping support

- **WHEN** current passing direct tests and recorded checks support the same verified criterion
- **THEN** the summary counts it once in the overlap and the dashboard groups it separately using verified criteria as the denominator

#### Scenario: RPT-007-02 Show imported descriptions

- **WHEN** an imported requirement has a description and no explicit criteria
- **THEN** JSON, Markdown and HTML retain its description and the requirements view allows searching for it

### Requirement: RPT-008 Chart the verification trend

`vt report --format html --trend <n>` SHALL chart the verified, partially verified, failed and without-evidence requirements of the last n first-parent revisions, using the same trend as `vt history --trend`, offline and without a chart library.

#### Scenario: RPT-008-01 Match the trend output

- **GIVEN** recorded evidence over several commits
- **WHEN** the operator generates the HTML report with `--trend 10`
- **THEN** the chart, its value table and the embedded report data show the same values as `vt history --trend --limit 10 --format json`, with regressions and recoveries marked on their revisions

#### Scenario: RPT-008-02 Draw gaps as gaps

- **GIVEN** a revision without recorded evidence between revisions with evidence
- **WHEN** the operator generates the HTML report with a trend
- **THEN** that revision is shaded as a gap, no value is drawn on it and no line joins the revisions on either side

#### Scenario: RPT-008-03 Keep the trend optional

- **WHEN** the operator omits `--trend`, uses it outside HTML or gives a limit outside 1 to 1000
- **THEN** the report has no trend section, or the command fails without writing a report
