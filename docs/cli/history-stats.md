# vt history stats

Compare normalized payload sizes for this project with the size of the whole SQLite database.

## Usage

```text
vt history stats [--format text|json]
```

## Arguments and options

| Argument | Meaning |
| --- | --- |
| `--format` | Optional. Use text (default) or json. |

## Examples

```sh
vt history stats
vt history stats --format json
```

The report includes the [history status fields](history-status.md) plus these measurements.

| JSON field | Meaning |
| --- | --- |
| `definitions`, `definition_references` | Shared definitions and the number of references to them across runs. |
| `facts` | Stored fact records. A compact group may represent many checks in one fact. Other attempts can produce several facts. |
| `logical_bytes` | Uncompressed payloads including run metadata and each use of a definition. |
| `deduplication_saved_bytes` | Bytes saved by storing shared definitions once. |
| `compression_saved_bytes` | Bytes saved by encoding facts, including the cost of block headers. |
| `stored_bytes` | Logical bytes minus both savings. Excludes keys, indexes, legacy tables and SQLite overhead. |
| `database_bytes` | Page count times page size for the entire database, including other projects, free pages and indexes. Excludes sidecar files. |

For example, two runs sharing a 300-byte definition save 300 bytes through reuse. If a separate 900-byte fact occupies 200 bytes encoded, compression saves another 700 bytes. Neither saving predicts how many pages SQLite can release. An empty project can have zero stored payload bytes and a nonzero database size. With a write-ahead log, the database image can differ from the main file on disk.

## Cost and limits

The command visits each run and measures record lengths and block headers without decompressing every fact. SQLite may use temporary space proportional to the number of distinct definition references. For just the run counts, use [vt history status](history-status.md), which reads run headers only. Both reports use one consistent snapshot. Missing references, impossible size totals or unsupported block headers can prevent a size report even when run counts are available.

## Example output

Excerpt from an initialized project before any verification runs.

```text
Logical bytes: 0
Deduplication saved bytes: 0
Compression saved bytes: 0
Stored bytes: 0
```

## Exit codes

0 on success and 1 on error. Requires schema 13 or later. This read-only report measures storage. It does not certify payload integrity or repair corrupt data. See [storage and recovery](../data-model.md#fact-storage-and-accounting).

## Related commands

[vt history status](history-status.md) · [vt history](history.md)
