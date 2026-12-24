# vt init

Initialize local configuration and SQLite storage.

## Usage

```text
vt init
```

## Arguments and options

This command takes no arguments or options.

## Prerequisites

Run in the root of the Git worktree with write access. vt does not verify a project in a subdirectory of a repository. Git is optional for discovery. Existing configuration is preserved.

## Examples

```sh
vt init
```

## Example output

```text
Database: .veritrellis/state.db
```

## Exit codes

0 on success and 1 on error.

## Common errors

If initialization fails, check the project root and database path in [configuration](../configuration.md).

## Related commands

[vt scan](scan.md) · [vt profiles discover](profiles-discover.md) · [Command index](README.md) · [Troubleshooting](../troubleshooting.md)
