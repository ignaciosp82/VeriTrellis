## Context

`project.ReadVerificationTrend` already returns the per-revision counts, gaps, regressions and recoveries that `vt history --trend --format json` prints. The HTML report is a Go template with an offline dashboard (Spanish, scripted) and a full report (English, readable without JavaScript).

## Decisions

- **Opt-in flag.** `--trend <n>` (1 to 1000) is valid only with `--format html`, like `--pilots`. Without it the HTML is unchanged, so existing pipelines keep their output and do not need Git history. With it, a trend that cannot be read (no Git history or no evidence) is an error rather than a silently missing section.
- **Same data.** The chart reads `ReadVerificationTrend` with the given limit, unchanged, and embeds it as `trend` in the report data. The values therefore match `vt history --trend --limit <n> --format json`.
- **Rendering.** The server renders an inline SVG with the template; no chart library and no script are needed, so the chart works offline and in the full report with JavaScript disabled. One template renders both views with labels in their language. A table under the chart in the full report gives exact values for screen readers and printing.
- **Series.** Requirements verified, partially verified, failed and without evidence, in the status colors of `docs/style-guide.md` (report-chart green `#11a389`, failing `#c53030`, informational `#1769aa`, unknown `#6b7280`). Partially verified and without evidence lines are dashed so equal values stay distinguishable.
- **Gaps.** A gap revision gets a shaded column and no point in any series. Lines restart after it instead of interpolating.
- **Transitions.** A red down triangle marks a revision with regressions and a green up triangle one with recoveries; their tooltips name the requirements.
- **Scale.** The y axis runs from zero to the largest scope on the path with at most five whole-number gridlines. At most eight revision labels are shown; the newest is always labelled.

## Risks

- Large limits make columns narrow. Tooltips and the table still give every value.
- A CI job with a shallow clone or a fresh database shows few revisions. That reflects the evidence available, not an error.

## Outside this change

Interactive zoom or filtering of the chart, a trend in Markdown or JSON reports, and enabling the trend in this repository's published report.
