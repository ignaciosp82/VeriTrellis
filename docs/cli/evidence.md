# vt evidence add-manual

Record a human review for a manual criterion.

## Usage

```text
vt evidence add-manual --requirement <id> --criterion <id> --author <name> --result passed|failed --description <text>
```

## Arguments and options

| Argument | Meaning |
| --- | --- |
| `--requirement` | Required imported requirement ID. |
| `--criterion` | Required manual criterion ID. |
| `--author` | Required reviewer name. |
| `--result` | Required decision, passed or failed. |
| `--description` | Required observations supporting the decision. |

## Prerequisites

Declare the [manual criterion](../test-mappings.md), commit the mapping and review the clean revision. Substitute your own observations and reviewer name.

## Examples

```sh
vt evidence add-manual --requirement UI-001 --criterion UI-001-01 --author "Reviewer" --result passed --description "Keyboard focus reached every control"
```

## Example output

```text
Manual review: 1
```

## Exit codes

0 when the review is recorded, including a failed review. 1 on error.

## Common errors

If the criterion is automated, inspect its mapping. Record reviews only for criteria explicitly marked manual.

## Related commands

[vt history](history.md) · [vt evidence export](evidence-export.md) · [Command index](README.md) · [Troubleshooting](../troubleshooting.md)
