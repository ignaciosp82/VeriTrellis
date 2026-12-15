# vt report

Export states, evidence and revision comparisons.

## Usage

```text
vt report [--format markdown|json|html] [--base <revision>] [--pilots <file>]
```

## Arguments and options

| Argument | Meaning |
| --- | --- |
| `--format` | Optional. Choose markdown (default), json or standalone html. |
| `--base` | Optional ancestor revision. Defaults to git.base_revision or the first parent. |
| `--pilots` | Optional JSON file for HTML only. Each array entry has a title, result and optional detail string. |

## Prerequisites

Import requirements first. Keep generated files outside the checkout. Markdown and HTML link changes to evidence rows. JSON includes IDs and fragments.

## Examples

The offline HTML dashboard uses Spanish navigation. Search across criteria, source files and test selectors, or select a pending action to filter the table. CSV exports the visible rows. JSON downloads the project report or the pilot results on the pilot tab. Open the full report to compare revisions and follow evidence links. This view also works with JavaScript disabled.

To add independent CI results, supply a file like this with `--pilots ../pilots.json` alongside `--format html`. Omit the option to hide the pilot tab.

```json
[{"title":"Discount recovery","result":"PASSED","detail":"100% verified, zero regressions"}]
```

```sh
vt report
vt report --format json
vt report --base HEAD~1 --format html > ../verification.html
```

## Example output

```text
# VeriTrellis report: discount
```

## Exit codes

0 on success and 1 on error.

## Common errors

If the default base is unavailable, inspect the comparison diagnostic. Supply an accessible ancestor with comparable recorded checks.

## Related commands

[vt gate](gate.md) · [Command index](README.md) · [Troubleshooting](../troubleshooting.md)
