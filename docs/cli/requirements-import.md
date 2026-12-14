# vt requirements import

Preview or apply requirement and criterion changes.

## Usage

```text
vt requirements import [--apply]
```

## Arguments and options

| Argument | Meaning |
| --- | --- |
| `--apply` | Optional. Persist the reviewed import in SQLite. |

## Prerequisites

Initialize the project and review the discovered sources. Preview the changes again after any source edit.

## Examples

```sh
vt requirements import
vt requirements import --apply
```

## Example output

```text
Requirements import applied.
```

## Exit codes

0 on success and 1 on error.

## Common errors

Resolve duplicate IDs and incompatible formats at the source, then preview again.

## Related commands

[vt requirement](requirement.md) · [Command index](README.md) · [Troubleshooting](../troubleshooting.md)
