# vt history status

Inspect normalized history for the current project in a read-only SQLite snapshot.

## Usage

```text
vt history status [--format text|json]
```

## Arguments and options

| Argument | Meaning |
| --- | --- |
| `--format` | Optional. Use text (default) or json. |

## Examples

```sh
vt history status
vt history status --format json
```

Check `provider` and `schema_version` first. Of the `runs` recorded locally, `partial_runs` counts those with unfinished selections. A completed run can include failures. A partial run can include valid committed attempts. Inspect [individual attempts](history.md) before deciding whether to rerun anything.

SQLite works offline. With `sync_supported` false, `pending_records` is unknown (JSON `null`). An empty history also reports an unknown pending count. A partial run does not imply a synchronization backlog.

## Example output

Excerpt from an initialized project before any verification runs.

```text
Runs: 0
Partial runs: 0
Synchronization: unsupported
Pending records: unknown
```

## Exit codes

0 on success, including partial runs. 1 on error. Use an initialized database with normalized history support (schema 13 or later). This command does not migrate or repair storage. Back up older databases before [upgrading](../data-model.md#legacy-evidence-and-migration).

## Related commands

[vt history stats](history-stats.md) · [vt status](status.md)
