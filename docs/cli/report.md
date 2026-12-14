# vt report

Export states, evidence and revision comparisons.

## Usage

```text
vt report [--format markdown|json|html] [--base <revision>]
```

## Arguments and options

| Argument | Meaning |
| --- | --- |
| `--format` | Optional. Choose markdown (default), json or standalone html. |
| `--base` | Optional ancestor revision. Defaults to git.base_revision or the first parent. |

## Prerequisites

Import requirements first. Keep generated files outside the checkout. Markdown and HTML link changes to evidence rows. JSON includes IDs and fragments.

## Examples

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
