# Stability and compatibility

This page says which parts of VeriTrellis you can build on and what may change between releases. It describes the promises that start with v1.0.0 and how releases before it already behave.

## Versioning

Releases follow [Semantic Versioning](https://semver.org/). Tags look like `v1.2.3`, and release candidates like `v1.2.3-rc.1`.

| Release | May change a stable surface? |
| --- | --- |
| Patch (`1.2.x`) | No. Fixes only. A fix can change a wrong result, such as an outcome that contradicted its own evidence. |
| Minor (`1.x.0`) | Only by adding: new commands, flags, settings, JSON fields, MCP tools, MCP fields and database tables or columns. A minor release may also deprecate a surface. |
| Major (`x.0.0`) | Yes. Removals and incompatible changes are listed in the release notes with the upgrade steps. |

Before v1.0.0, a minor release (`0.x.0`) may still make incompatible changes. The release notes list them. The rules below already hold for the database and the evidence bundle, and the other surfaces follow them as closely as possible.

### Package checks

The native smoke test compares the project license and dependency notices with the source documents. Blank project licenses fail packaging. Linux and macOS archives store the executable with mode `0755` and both documents with mode `0644`. Checks inspect those modes before extraction.

### Release retries

The tag workflow checks that the distribution directory contains only the six native archives and their SHA-256 manifest. It compares each uploaded draft asset against the local files by name, upload state and SHA-256 digest. A retry uploads only absent assets and checks the full draft again before publication. If a local file or draft asset is unexpected, incomplete or has different bytes, publication stops. Review the build inputs, tag, artifact provenance and draft contents before retrying. Never treat a missing remote digest as a match. The workflow does not delete assets. Check the release notes on existing drafts because generated notes are added only when creating a draft.

## Stable surfaces

From v1.0.0 these surfaces are stable:

| Surface | Promise |
| --- | --- |
| [Commands and flags](#command-line) | Names, flags, arguments and exit codes keep their meaning. |
| [JSON output](#json-output) | Existing fields keep their name, type and meaning. New fields may appear. |
| [Configuration files](#configuration-files) | A file accepted by one 1.x release is accepted by every later 1.x release with the same meaning. |
| [Database](#database-schema-and-migrations) | A later 1.x release opens and upgrades the database of an earlier one without losing evidence. |
| [MCP tools](#mcp-tools) | Tool names, input fields and result fields keep their meaning. New tools and fields may appear. |
| [Evidence bundles](#evidence-bundles) | Every 1.x release imports a bundle written by any 1.x release with the same schema. |
| [Release assets](#release-assets) | Asset names, targets and the checksum manifest keep their format. |

## Command line

The [CLI reference](cli/README.md) lists every command. From v1.0.0:

- A command, flag or positional argument is not removed or renamed in a minor release. A flag keeps its default.
- A command never runs a check that was not approved. `vt verify` and `vt requests` run nothing without `--approve` and the digest of the plan you reviewed.
- Approval digests identify one plan in one workspace. They change when the command, profile, mapping, configuration, executable or revision changes. Do not store them across releases: run `--dry-run` again with the binary that will execute the plan.
- Text output, Markdown and HTML reports are for people. Their wording and layout may change in any release. Scripts should read JSON or exit codes.

### Exit codes

| Command | Exit codes |
| --- | --- |
| `vt gate` | 0 passed, 1 failed, 2 indeterminate, 3 command error. |
| `vt release verify` | 0 approved, 1 rejected, 2 incomplete, 3 command error. |
| All other commands | 0 on success, 1 on error. |

A minor release may give a new meaning to a new exit code only for a new command or flag. Treat any nonzero code as a failure in CI.

### JSON output

`--format json` output is stable. Field names use `snake_case`. A minor release may add fields and new values of an enumeration such as an evidence type. Ignore fields you do not know, and handle values you do not know as unknown rather than as success. Removing or renaming a field, changing its type or changing its meaning needs a major release.

The evidence outcomes `PASSED`, `FAILED`, `ERROR`, `SKIPPED` and `TIMEOUT`, the states `VERIFIED`, `PARTIALLY_VERIFIED`, `FAILED`, `NEEDS_REVIEW` and `PENDING`, the gate decisions `PASSED`, `FAILED` and `INDETERMINATE`, and the flaky check statuses `FLAKY`, `UNCONFIRMED`, `NO_OUTCOME` and `CONSISTENT` of `vt history --flaky`, and the request states `PENDING`, `STARTED`, `COMPLETED`, `INTERRUPTED`, `REJECTED` and `STALE` of `vt requests` are part of this contract. A new value only appears in a minor release for a new kind of result, and never turns an existing result into a pass.

The badge files written by [vt badges](cli/badges.md) keep their names. The `.json` files follow the [Shields endpoint schema](https://shields.io/badges/endpoint-badge). The message text may change, so read the JSON report for numbers.

## Configuration files

| File | Unknown fields | Promise |
| --- | --- | --- |
| `veritrellis.toml` | Ignored | Existing keys keep their meaning and default. A new key never changes the behavior of a file that does not set it. |
| [Test mappings](test-mappings.md) (YAML) | Rejected | Existing fields keep their meaning. |
| [Quality gate policy](quality-gates.md) (TOML) | Rejected | Existing rules and exceptions keep their meaning. |
| [Dependency graph](configuration.md#dependency-graph) (JSON) | Rejected | `"version": 1` keeps its meaning. A change that older releases cannot read uses a new version. |

Because `veritrellis.toml` ignores unknown keys, an older release reading a newer configuration skips settings it does not know. Pin the vt version in CI, as the [downstream templates](../examples/downstream-js/) do, so every job reads the configuration the same way.

Profiles keep their `result_format` values (`exit-code`, `go-test-json`, `pytest`, `junit-xml`, `mutation-json`, `osv-scanner`, `govulncheck`) and the way each one maps results to outcomes. The environment variables `VT_JUNIT_REPORT_DIR`, `VT_REPORT_DIR`, `VT_EVIDENCE_SIGNING_KEY` and the `{report_dir}` placeholder keep their meaning. Requirement importers keep reading the formats listed in [supported formats](architecture.md#select-an-importer). When an upstream format changes, vt may learn the new form in a minor release while it keeps reading the old one.

## Database schema and migrations

The SQLite database records its schema version in `PRAGMA user_version` and its owner in `PRAGMA application_id`. See the [data model](data-model.md) and [legacy evidence and recovery](data-model.md#legacy-evidence-and-migration).

- **Forward only, automatic.** A command that writes, such as `vt init`, `vt requirements import`, `vt verify`, `vt evidence add-manual` or `vt evidence import`, upgrades an older database in one transaction. A failed upgrade leaves the database unchanged.
- **Reads do not upgrade.** `vt status`, `vt report`, `vt history`, `vt history doctor`, `vt history stats`, `vt history status`, `vt gate`, `vt badges`, the listings of `vt requests` and MCP queries open the database read-only and read supported older schemas as they are. The three history diagnostics require schema 13 or later. An MCP request tool, once enabled, writes and upgrades like `vt verify`.
- **No downgrade.** A release refuses a database written by a newer schema with `unsupported schema version`. Keep a copy of the database before you try a newer release if you may go back.
- **Evidence is kept.** Migrations add tables, columns and indexes and fill new columns with defaults. They never delete or rewrite recorded outcomes. Evidence recorded before an upgrade keeps unknown values for data that did not exist then, such as provenance or failure kind.
- **Every 1.x release reads every earlier 1.x database.** A major release may drop the upgrade path from schemas older than the previous major release. Its notes say which.

The database is local state, not an exchange format. Do not commit it or share it between machines. Move evidence with [evidence bundles](#evidence-bundles) instead. Its tables and columns may change in any release, so do not query it directly: use JSON output or MCP.

## MCP tools

[vt mcp serve](cli/mcp.md) exposes read-only, idempotent tools over stdio. Tools that record requests appear only when the [configuration](configuration.md#agent-requests) allows them. The server reports the vt version in its MCP handshake.

- A tool is not removed or renamed in a minor release. Every tool of a default session stays read-only, and no tool runs a check, edits a project file or records evidence.
- Input fields keep their meaning and defaults. A new input field is optional.
- Result fields follow the [JSON output](#json-output) rules: fields may be added, never removed or changed.
- Limits such as page sizes may grow but not shrink in a minor release. Pagination cursors are opaque and valid only for the same revision and filter.

## Evidence bundles

[vt evidence export](cli/evidence-export.md) writes bundles with `"schema": "veritrellis.evidence/v1"` in `manifest.json`. An incompatible bundle format gets a new schema name. A release that writes a new schema keeps importing `v1` for the rest of its major version. Trust rules are unchanged: a bundle from an unknown signer, another project or a modified file is always rejected.

## Release assets

Each release publishes `vt_<version>_<os>_<arch>.tar.gz` (`.zip` on Windows) with the `vt` or `vt.exe` executable, and `SHA256SUMS.txt`. A target is not dropped in a minor release. `vt --version` prints `vt <version> (<commit>)`.

## Not covered

These may change in any release:

- Go packages. Everything under `internal/` is private, and vt has no Go API.
- Wording of text output, error messages, Markdown reports, the HTML dashboard and the badge message text.
- The SQLite tables and columns themselves (only the upgrade path is promised).
- The agent skill installed by [vt integrate](cli/integrate.md). Rerun it after upgrading.
- Examples, repository scripts and the downstream CI templates, which are pinned to a release.
- Behavior that is documented as experimental or in preview.
- Which groups `vt profiles discover` proposes, their names and notes. Its approval and JSON fields are stable.
- Which tests `vt suggest` lists, their scores and rationale. Its approval and decision records are stable.

## Deprecation

A surface is deprecated in a minor release before its removal. The release notes and the documentation say what replaces it. When possible, using it prints a warning to standard error, never to standard output or JSON. It keeps working until the next major release.

## Coverage of new work

Features still in progress join these rules when they ship in a release. Until then they are not covered. None is pending at the moment.

## Current inventory

CI checks that this list matches the CLI, the MCP server, the database and the release script.

- Commands: `vt init`, `vt scan`, `vt requirements import`, `vt requirement`, `vt status`, `vt verify`, `vt evidence add-manual`, `vt evidence export`, `vt evidence import`, `vt evidence keygen`, `vt history`, `vt history doctor`, `vt history stats`, `vt history status`, `vt diff`, `vt report`, `vt badges`, `vt gate`, `vt release verify`, `vt integrate`, `vt profiles discover`, `vt profiles migrate`, `vt suggest`, `vt requests`, `vt mcp serve`.
- MCP tools: `get_project_status`, `list_requirements`, `get_requirement_details`, `list_failed_verifications`, `get_requirement_coverage`, `get_affected_requirements`, `get_latest_evidence`, `get_verification_trend`, `get_flaky_checks`.
- Opt-in MCP tools: `preview_verification`, `request_verification`, `propose_mapping`, `propose_manual_evidence`, `get_request`.
- Database schema version: 16.
- Evidence bundle schema: `veritrellis.evidence/v1`.
- Release targets: `windows/amd64`, `windows/arm64`, `darwin/amd64`, `darwin/arm64`, `linux/amd64`, `linux/arm64`.
