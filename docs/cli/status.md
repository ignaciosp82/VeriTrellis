# vt status

Summarize verification coverage for the current revision.

## Usage

```text
vt status [--format text|json]
```

## Arguments and options

| Argument | Meaning |
| --- | --- |
| `--format` | Optional. Use text (default) or json. |

## Prerequisites

Initialize and import requirements. A clean Git revision lets vt determine which evidence is current.

## Examples

```sh
vt status
vt status --format json
```

## Example output

```text
Criteria: 0 verified, 0 failed, 1 pending
```

## Exit codes

0 on success and 1 on error.

## Common errors

A pending criterion can have historical evidence. Check the revision, profile and execution context before rerunning. If a test ran under several profiles, the latest attempt of each one must pass.

## Related commands

[vt verify](verify.md) · [Command index](README.md) · [Troubleshooting](../troubleshooting.md)
