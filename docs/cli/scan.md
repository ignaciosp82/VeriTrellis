# vt scan

Discover importable specifications without saving requirements.

## Usage

```text
vt scan
```

## Arguments and options

This command takes no arguments or options.

## Prerequisites

Run from the project root. Configure paths for sources outside automatic discovery.

Spec Kitty also accepts legacy Spec Kit documents. Automatic scans warn about
this overlap and default to Spec Kit. Set `importer = "spec-kitty"` under
`[paths]` with explicit `specifications` to select Spec Kitty for scan and import.

## Examples

```sh
vt scan
```

## Example output

```text
Importable requirements: 1
```

## Exit codes

0 on success and 1 on error.

## Common errors

If the count is zero, check source patterns and importer selection in [configuration](../configuration.md).

## Related commands

[vt requirements import](requirements-import.md) · [Command index](README.md) · [Troubleshooting](../troubleshooting.md)
