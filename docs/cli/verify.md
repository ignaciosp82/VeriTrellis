# vt verify

Preview and approve automated checks.

## Usage

```text
vt verify --requirement <id> --criterion <id> --profile <name> MODE
vt verify --all MODE
vt verify --changed [--base <revision>] MODE
MODE = --dry-run [--format text|json] | --approve <digest>
```

## Arguments and options

| Argument | Meaning |
| --- | --- |
| `--requirement` | Requirement ID for a single check. |
| `--criterion` | Criterion ID for a single check. |
| `--profile` | Matching profile name for a single check. |
| `--all` | Select all configured automated checks. Review blocked and excluded entries. |
| `--changed` | Select checks affected by explicit links to changed files. Unlinked files can have unknown impact. |
| `--base` | Optional ancestor revision. Defaults to git.base_revision or the first parent. Only with changed selection. |
| `--dry-run` | Preview commands and obtain the approval digest. |
| `--format` | Preview only. Use text (default) or json. |
| `--approve` | Execute the reviewed plan using its exact digest. |

## Prerequisites

Use a clean commit, [mapped tests](../test-mappings.md) and an authorized [runner](../configuration.md). Choose one selection and one mode. Review every command, timeout and execution environment before approving.

## Examples

```sh
vt verify --all --dry-run --format json
vt verify --all --approve DIGEST_FROM_PREVIEW
vt verify --changed --base HEAD~1 --dry-run
vt verify --requirement DIS-001 --criterion DIS-001-01 --profile negative-discount --dry-run
```

## Example output

```text
Result: PASSED DIS-001 / DIS-001-01 [negative-discount], evidence 1
```

## Exit codes

0 for a successful preview or passing execution. 1 for blocked plans, errors or nonpassing execution.

## Common errors

A stale digest requires a new preview. For blocked profiles check the [execution policy](../security.md). A changed selection may be empty.

## Related commands

[vt status](status.md) · [Command index](README.md) · [Troubleshooting](../troubleshooting.md)
