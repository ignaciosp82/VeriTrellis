# Data model

`veritrellis.toml` stores project configuration. SQLite stores local state.
The initializer applies migrations atomically using SQLite's `user_version`.
It rejects databases created by newer schema versions. See
[stability and compatibility](stability.md#database-schema-and-migrations)
for the migration policy.

The [history storage decision](architecture.md#history-storage-decision) traces current reads, writes and migrations. Schema 13 extends schema 12 in place.

The first migration records the project name and initialization time.
Version 2 adds requirements and their acceptance criteria. Each record has a
local row ID, a source-local key, an optional external ID and a heading line.
A requirement provides the source path for its criteria. Reimport updates
matching rows in place. Items without an external ID can be addressed as
`local:<row-id>` within that project database. Mapping files name them by
source and heading instead, because row IDs differ between databases. Configured
mappings live in YAML files and are resolved at query time. Version 3 adds historical
verification evidence keyed to the criterion row. Each result stores the
revision, test selector, profile, arguments, execution and environment
fingerprints, normalized outcome, exit code if present, duration and timestamp.
Version 4 adds manual evidence, also keyed to the criterion row. A review
stores its revision, criterion and manual mapping fingerprint, author,
description, outcome and timestamp.
Version 5 classifies automated evidence by type and origin. Version 6 marks
retired requirements and criteria and records which items each import
contained. Version 7 gives every automated and manual record a stable
`evidence_uid`, stores portable and strict execution-context fingerprints for
automated evidence, and records `imported_from` (trusted signer and bundle
digest) for evidence received through `vt evidence import`. Upgrading assigns
identifiers to existing records.
Version 8 adds `failure_kind` to automated evidence: the JUnit XML element,
`failure` or `error`, behind a `FAILED` case. It is empty for other results,
other result formats and evidence recorded before the upgrade.
Version 9 adds `scan_json` to automated evidence: the normalized dependency
scan of an `osv-scanner` profile (threshold, package count, findings with
package, version, advisory and severity, violations, or the reason it could
not be judged). The same column stores a native `govulncheck` scan with a `go` object for the scanner version, database, modification time, module inventory and uncalled advisories. Findings carry symbol, caller and optional fixed version. Other formats and older evidence leave the column empty.
Version 10 adds indexes on automated and manual evidence by criterion,
recording time and row ID, the order in which every command reads a
criterion's history. Upgrading builds them from existing records and changes
no data. Read-only commands give the same results on an older database
without them, more slowly on long histories.
Version 11 adds `mutation_json` to automated evidence: the normalized report of
a `mutation-json` profile (tool and version, minimum score, score, one count
per mutant status, up to 100 mutants without a kill with their location and
covering tests, or the reason it could not be judged). Other formats and older
evidence leave the column empty.
Version 12 adds `agent_request`: requests that agents make through MCP and
decisions on `vt suggest`, with
their kind, state, commit, selection, reason, reported client name, dates and a
JSON payload: the requested operations with the result and evidence ID of each,
the proposed test links, or the drafted review.
Requests are not evidence and evidence bundles leave them out.

## Normalized local history

Version 13 adds a project-scoped history provider to the configured SQLite database, normally `.veritrellis/state.db`. Back up the database while writers are stopped before trying this version. Writes upgrade automatically, reads do not. Older binaries reject a newer schema. To revert after commit, preserve the upgraded copy and restore the backup with the older binary. Changing `user_version` by hand does not downgrade data.

An approved invocation gets a fresh ID. Commands in a shared batch use that ID across transactions. Each committed group records process and case facts alongside its existing `verification_evidence` rows. The invocation remains partial until the last group commits. A failed check can belong to a complete run. An aborted group leaves earlier committed groups intact. Never rerun commands automatically after a storage error.

| Table | Role |
| --- | --- |
| `history_run` | Project and run key, selected checks, scope, timing, completion and size accounting |
| `history_definition` | Immutable, reusable definitions within a project |
| `history_run_definition` | Links from a run to its definitions |
| `history_fact` | Individual process, result and evidence records, including the original evidence UID |
| `history_assignment` | Unique process assignment for a selected mapping in a run |

The current CLI reads existing evidence tables for status, history, diff, reports, gates, badges and release verification. Bundles retain their existing format. The internal provider reads one run at a time and validates its graph. It does not expose a new command. A missing or corrupt run fails the read. No remote storage, network access or credentials are required.

For projects without `project.id`, `history_local_project` stores a database-local random ID generated once at upgrade. This ID survives renaming and is not portable trust. Each local invocation starts at attempt one and retries receive fresh IDs. The recorded scope is a snapshot of active imported criteria when the first group commits. Case duration remains unknown when unavailable. A missing grouped case has no normalized observation even when the compatibility projection reports an error or timeout.

The adapter limits a snapshot to 250,000 facts and definitions, 64 MiB of accounted payloads, identifiers and run metadata, 16 MiB per payload or metadata record and 4,096 bytes per record key. These are storage guards, not process memory limits. Exceeding a limit aborts the current transaction. Checksums detect accidental changes to fact payloads and run metadata. They do not authenticate the writer. Shared definitions must match byte for byte. Each extension checks the original selection and scope again, so many small launches can cost more than a grouped run. Measure this trade-off before tuning batching in #155.
