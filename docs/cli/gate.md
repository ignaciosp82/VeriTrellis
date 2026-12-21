# vt gate

Evaluate quality policies against recorded evidence.

## Usage

```text
vt gate --policy <file> [--base <revision>] [--format text|json]
```

## Arguments and options

| Argument | Meaning |
| --- | --- |
| `--policy` | Required TOML policy file. |
| `--base` | Explicit ancestor required for maximum_regressions. |
| `--format` | Optional. Use text (default) or json. |

## Prerequisites

Build a version with gate support. Commit the [policy](../quality-gates.md) and record both revisions in the same database. Evaluation reads existing evidence. See [changes in scope](../quality-gates.md#changes-in-scope) for new, revised or removed criteria.

## Examples

```sh
vt gate --policy release.toml --base HEAD~1 --format json
```

## Example output

```text
{"name":"maximum_regressions","threshold":0,"observed":0,"result":"PASSED","waived":false}
```

## Exit codes

0 passed, 1 failed, 2 indeterminate, 3 command error.

## Common errors

For INDETERMINATE inspect each rule’s reason. Check that the selected base and head have comparable evidence.

## Related commands

[vt report](report.md) · [Command index](README.md) · [Troubleshooting](../troubleshooting.md)
