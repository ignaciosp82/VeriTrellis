## Why

`vt history --trend` lists how verification evolved over recent commits, but the HTML report only shows the two-revision evolution. People who open the dashboard cannot see at a glance when requirements regressed, recovered or went unverified (issue #44, DESIGN 13.6).

## What Changes

Add `vt report --format html --trend <n>`. The report reads the same trend as `vt history --trend --limit <n>` and draws it as an inline SVG chart in the summary tab of the dashboard and in a new "Verification trend" section of the full report, with a table of the exact values. Gap revisions are shaded and lines are never joined across them. Regressions and recoveries are marked above their revision. The trend is also embedded in the report data, so the JSON download carries it. Without `--trend` the report is unchanged.

## Capabilities

### Modified Capabilities

- verification-reporting: chart the verification trend in the HTML report.

## Impact

CLI (`vt report`), HTML template and styles, documentation (CLI page, README, DESIGN 13.6, site) and self-verification mappings. No schema change and no change to how the trend is computed.
