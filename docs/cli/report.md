# vt report

Export states, evidence and revision comparisons.

## Usage

```text
vt report [--format markdown|json|html] [--base <revision>] [--pilots <file>] [--trend <n>]
```

## Arguments and options

| Argument | Meaning |
| --- | --- |
| `--format` | Optional. Choose markdown (default), json or standalone html. |
| `--base` | Optional ancestor revision. Defaults to git.base_revision or the first parent. |
| `--pilots` | Optional JSON file for HTML only. Each array entry has a title, result and optional detail string. |
| `--trend` | Optional for HTML only. Chart the verification trend over the last n first-parent revisions, from 1 to 1000. |

## Prerequisites

Import requirements first. Keep generated files outside the checkout. Markdown and HTML link changes to evidence rows. JSON includes IDs and fragments.

## Removals

Import the base and head from clean Git checkouts into the same database. The comparison lists removed requirements and criteria separately from failed checks in the `removed` array. Without a recorded base import, removals cannot be inferred. For databases created before schema 6, reimport the base first to capture its membership.

## Examples

The offline HTML dashboard uses Spanish navigation. Search across criteria, source files and test selectors, or select a pending action to filter the table. CSV exports the visible rows. JSON downloads the project report or the pilot results on the pilot tab. Open the full report to compare revisions and follow evidence links. This view also works with JavaScript disabled.

To add independent CI results, supply a file like this with `--pilots ../pilots.json` alongside `--format html`. Omit the option to hide the pilot tab.

```json
[{"title":"Discount recovery","result":"PASSED","detail":"100% verified, zero regressions"}]
```

## Verification trend

`--trend 10` adds a chart of the [verification trend](history.md#trend-across-revisions) to the summary tab and a "Verification trend" section to the full report. It shows the requirements verified, partially verified, failed and without evidence at each revision, oldest first, with the same values as `vt history --trend --limit 10 --format json`. Shaded columns are gaps without evidence: no value is drawn and lines are not joined across them. A red ▼ marks regressions and a green ▲ recoveries; hover a point or marker for details. The full report lists the exact values in a table, and the JSON download includes the trend. The chart is plain SVG and needs no network or script. It needs a Git repository with recorded evidence; check out enough history in CI, for example with `fetch-depth: 0`.

```sh
vt report
vt report --format json
vt report --base HEAD~1 --format html > ../verification.html
vt report --format html --trend 10 > ../verification.html
```

## Example output

```text
# VeriTrellis report: discount
```

## Evidence classification

Set the project name and declare the purpose of generic commands in `veritrellis.toml`.

```toml
[project]
name = "Discount service"

[profiles.discount]
selector = "negative-discount"
command = ["node", "--test", "discount.test.mjs"]
timeout_seconds = 30
evidence_type = "test"
evidence_origin = "local"
```

Types are `test`, `documentation`, `analysis`, `infrastructure`, `artifact` and `receipt`.
Go test JSON, pytest and JUnit XML default to test. Generic commands default to unclassified.
Origins are `local`, `docker`, `github-actions`, `gitlab-ci` and `external`.
The default follows the runner, with external as the default for local receipt checks.
Use receipt for a check of previously recorded results. Its method is recorded and
its selected evidence is marked reused. Manual reviews are classified automatically.
These declarations describe the approved profile and do not authenticate a provider.

The JSON summary counts verified criteria with a selected passing
direct test (`direct_test_criteria`) and with a recorded result, external provider
or manual approval (`external_or_manual_criteria`). The counts may overlap.
The HTML breakdown uses verified criteria as its denominator and counts the overlap
(`mixed_support_criteria`) in a separate group. Each verified criterion appears once.
The Evidence tab counts selected records by type.
`dependency_scans` counts OSV `lockfiles` and govulncheck `modules` separately. Each target contributes once to the combined totals for
`compliant`, `violating` (with the sum of their `violations`) and `incomplete`
(no current scan, or only an `ERROR` or `TIMEOUT`). The security badge reads it.
`mutation_scores` counts each file or directory with a [`mutation-json`](../configuration.md#mutation-reports)
profile once as `passing`, `failing` or `incomplete`, and adds up the `killed`
and `survived` mutants of the judged ones. `score` is their percentage, or null
when unknown. The mutation badge reads it.
Historical records and superseded results on the same revision (stale) contribute
to neither metric. Older databases retain unknown provenance after migration.

Combine type, origin, method and freshness filters to match a single observation.
Use the evidence tab to export one CSV row per matching observation.

## Exit codes

0 on success and 1 on error.

## Common errors

If the default base is unavailable, inspect the comparison diagnostic. Supply an accessible ancestor with comparable recorded checks.

## Related commands

[vt gate](gate.md) · [Command index](README.md) · [Troubleshooting](../troubleshooting.md)
