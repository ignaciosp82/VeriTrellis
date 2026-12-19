## ADDED Requirements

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
