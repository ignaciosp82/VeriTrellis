# vt requirement

Inspect source, criteria, task links, files, tests and evidence.

## Usage

```text
vt requirement [--format text|json] <id>
```

## Arguments and options

| Argument | Meaning |
| --- | --- |
| `--format` | Optional. Use text (default) or json. |
| `<id>` | Required imported requirement ID. Place after flags. |

## Prerequisites

Import the requirement first. Use the ID from the source or import preview.

## Examples

```sh
vt requirement DIS-001
vt requirement --format json DIS-001
```

## Example output

```text
Requirement: DIS-001 Reject negative discounts
```

## Exit codes

0 on success and 1 on error.

## Common errors

For missing test links, compare the criterion ID and selector with the [mapping file](../test-mappings.md).

## Related commands

[vt history](history.md) · [Command index](README.md) · [Troubleshooting](../troubleshooting.md)
