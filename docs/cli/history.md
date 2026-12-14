# vt history

Read chronological attempts and reviews, including retries.

## Usage

```text
vt history [--format text|json] <id>
```

## Arguments and options

| Argument | Meaning |
| --- | --- |
| `--format` | Optional. Use text (default) or json. |
| `<id>` | Required imported requirement ID. Place after flags. |

## Prerequisites

Use an imported requirement in the same project database. Previous results refer to the same check or manual criterion.

## Examples

```sh
vt history DIS-001
vt history --format json DIS-001
```

## Example output

```text
Verification history for DIS-001 Reject negative discounts
```

## Exit codes

0 on success and 1 on error.

## Common errors

An empty history means this database has no recorded evidence for the requirement. Check the configured storage path.

## Related commands

[vt status](status.md) · [Command index](README.md) · [Troubleshooting](../troubleshooting.md)
