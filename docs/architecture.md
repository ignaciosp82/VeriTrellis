# Architecture

`cmd/vt` exposes the CLI. Application services coordinate project discovery,
configuration and persistence. The CLI and the local MCP server
share project queries for requirements and evidence.

The initial entry point is `vt init`. It operates on the current directory,
looks for specification files and test framework markers, and prepares local
configuration and storage. `vt scan` discovers current OpenSpec capability
specs, plus Markdown and native YAML configured in `[paths].specifications`.
`vt requirements import` previews their requirements and criteria,
and `--apply` persists them to SQLite. `vt requirement <id>` resolves imported
criteria against the YAML files configured in `[paths].mappings` and shows
the test identifiers and their mapping sources. `vt verify` plans and runs one
authorized check for a mapped criterion and records historical evidence.
`vt status` evaluates current conformity from SQLite and the local
verification context, in either text or JSON. It uses the same plan fingerprint
as execution and never runs verification profiles.

Declare a manual criterion with `manual: true` in its YAML mapping. Record
the review with `vt evidence add-manual --requirement <id> --criterion <id>
--author <name> --result passed|failed --description <text>`. The CLI
records the supplied author and binds the review to the current clean Git
revision. Status uses the newest review applicable to that criterion.

## History storage decision

[Decision #211](https://github.com/ignaciosp82/VeriTrellis/issues/211) follows the [package review](../openspec/changes/archive/2026-12-26-plan-history-delivery/design.md). The internal contracts below are implemented and covered by tests. The [SQLite adapter](../internal/project/history_sqlite.go) implements the local contract in [schema 13](data-model.md#normalized-local-history). The CLI and MCP retain the existing evidence projection. No provider switch, extra storage directory or network connection is required.

### Current paths and transaction boundaries

1. **Write.** [NewSharedRuns](../internal/project/verify.go) indexes the selected approvals by launch key. It checks membership before dispatch or cache reuse. In [verification_record.go](../internal/project/verification_record.go), `executeGroup` opens a write transaction and revalidates the plans. `runVerificationGroup` runs the command and attributes outcomes to individual checks without accessing SQL. After the clean revision check and any migration, `recordGroup` writes evidence and passes its UIDs to [history capture](../internal/project/history_capture.go). The normalized write uses the same connection. A failed test can have valid recorded evidence. A failed transaction cannot publish half the group. The lock spans the command. Rollback cannot undo external process side effects, so never rerun a command automatically after a storage error.
2. **Read.** In [status.go](../internal/project/status.go), `readCheckedRequirements` opens read-only, enables query-only access through the transaction helper, validates the schema and reads scope and evidence in one snapshot. Project code evaluates mappings, source freshness and profiles afterwards. MCP uses `ReadOnlyStatus` without Docker probing. Reads must not create, migrate or repair a database.
3. **Migration.** In [storage.go](../internal/project/storage.go), `initializeDatabase` invokes `migrate` under `BEGIN IMMEDIATE`. The helper enables foreign keys and defers rollback, committing only after successful work. `databaseVersion` checks ownership and supported versions. Only an empty unowned database can be initialized as new. A busy writer returns a blocked error. The [migration matrix](../internal/project/storage_migration_test.go) checks versions 1–16, rejection of 17, injected SQL failure, integrity, retry and repeated upgrade. It does not simulate power loss.

### Immutable objects

[Issue #151](https://github.com/ignaciosp82/VeriTrellis/issues/151) defines [schema 1](../internal/project/history_object.go). Compute lowercase hexadecimal SHA-256 over this exact concatenation. Integers are unsigned and big-endian. A frame is a 64-bit byte length followed by those bytes.

```text
ASCII "vt-history" | 00 byte | frame(project) | frame(kind) | uint32(schema) | frame(payload)
```

Project and kind must be nonempty UTF-8. Schema zero is reserved. Each definition payload concatenates framed UTF-8 fields in the following order. Empty optional fields still have a length. Compare bytes exactly without trimming, case folding or Unicode normalization. Reject invalid text before encoding. The artifact payload is raw bytes, including zero bytes.

| Kind | Fields in order |
| --- | --- |
| requirement | Logical ID, content digest |
| criterion | Requirement ID, requirement version, criterion ID, content digest |
| profile | Name, definition digest |
| mapping | Criterion version, profile version, case ID, manual fingerprint |
| context | Approval, portable fingerprint, strict fingerprint |
| artifact | Raw payload |

Changing field order or encoding requires a new schema. The [independent test vector](../internal/project/history_object_test.go) fixes the profile encoding. Definition retention returns an empty ID on invalid input or a conflicting stored value. Graph validation recomputes keys. Artifact reads validate before returning a copy. A damaged entry causes an error and must be recovered from a trusted source. Hash equality does not authenticate a publisher. Keep attempts, reviews, observations and import events distinct even when payloads match.

Hashing costs linear time in payload bytes. The in-memory artifact table copies on first insertion and read. Replays compare bytes without copying the full payload. Reproduce with `go test ./internal/project -run '^$' -bench HistoryArtifactReplay -benchmem`. A local isolated Go 1.27.5 Linux amd64 run on AMD EPYC 9V74 measured 232 B and five allocations per replay at both 1 KiB and 1 MiB. This excludes initial retention, database I/O and network transfer. See [runtime baselines](grouping-benchmark.md) for whole-command measurements.

### Provider contract and failure policy

[Issue #152](https://github.com/ignaciosp82/VeriTrellis/issues/152) defines [three interfaces](../internal/project/history_provider.go). Project code chooses policy, validates the graph and evaluates currentness. Storage owns isolation, durable ordering and atomicity. Use the project and run together for every lookup.

| Interface | Responsibility |
| --- | --- |
| historyReader | Return a detached, consistent single-run snapshot or an error. A missing run cannot count as a successful empty result. |
| historyPublisher | Also publish a complete snapshot atomically. Identical replay succeeds. Conflicting reuse leaves the original intact. |
| historySync | Optionally transfer missing immutable objects outside the publication transaction. Transferred objects alone cannot make a run visible. |

Queries require snapshot reads and project isolation. Writes also require the writer interface and atomic publication. Callers may require authenticated transport, authorized writes, signed manifests and rollback detection. Unknown or absent required guarantees block the operation before storage access. Providers must still enforce authorization at commit. A declaration is not proof of enforcement. Do not silently downgrade or retry against a weaker provider. See the [threat model](history-threat-model.md).

Run [historyContract](../internal/project/history_provider_test.go) against a fresh writable adapter. The test double uses a mutex and JSON copies for isolation. It exercises replay, conflicts, failed writes, detached reads and concurrent access. It cannot prove crash safety, remote authentication or persistence. In-memory validation indexes selections and memberships in linear space. A durable adapter must bound snapshots and query ranges before materializing them.

### Migration and alternatives

[SQLite implementation #153](https://github.com/ignaciosp82/VeriTrellis/issues/153) adds tables without replacing the evidence projection. [Legacy migration #154](https://github.com/ignaciosp82/VeriTrellis/issues/154) adds [optional links and compatibility views](data-model.md#legacy-evidence-and-migration). The [migration code](../internal/project/history_legacy.go) runs inside the existing write transaction. Reads on earlier versions keep using their original tables. The upgrade never invents historical observations or grants trust to an imported record. Preserve the default path, offline reads, legacy UIDs, ordering, source provenance and existing CLI, MCP, gate and bundle semantics. Take a consistent backup before upgrading. Compare counts, relationships, integrity and observable results before switching. Roll back failed transactions. After a committed incompatible upgrade, stop writers and restore the verified backup separately under the [compatibility policy](stability.md#database-schema-and-migrations). Keep the failed copy for diagnosis. Do not downgrade by editing the version number.

Keeping SQL in each query would duplicate policy across providers. Passing SQL connections through the domain would couple remote implementations to SQLite. A single mutable provider interface would grant unnecessary authority to readers. Network transfer inside a write transaction would extend lock time and complicate recovery. Keep interfaces in the project package until a separate leaf package is justified.


## Select an importer

Set `importer` under `[paths]` to use one importer consistently for scanning,
importing, and checking whether imported criteria still match their sources.

```toml
[paths]
importer = "kiro"
specifications = ["requirements-copy.md"]
```

Supported values are `auto`, `openspec`, `markdown`, `native`, `spec-kit`,
`spec-kitty`, `kiro`, `bmad`, `zeespec`, and `spectorque`. Omitting
`importer` uses automatic recognition. Explicit mode uses the configured
paths and reports incompatible documents before applying an import.
`openspec` also supports discovery under `openspec/specs/` when no paths
are configured. Format-specific conventions, such as ZeeSpec dimension
filenames, still apply.

## Generic Markdown

Set `specifications` under `[paths]`, for example
`specifications = ["ROADMAP.md", "docs/specs/**/*.md"]`. Paths and globs
are relative to the project. In automatic mode, OpenSpec capability files
retain their OpenSpec interpretation even if a generic glob also matches them.

Use titled headings such as `## REQ-001: Save preferences` for requirements.
Standalone `CA-xxx` headings are also importable. Use identified bullets
or nested headings such as `- AC-001: Preserve the choice` for criteria.
The scanner skips fenced examples and regions between
`<!-- veritrellis:ignore -->` and `<!-- veritrellis:resume -->`.

## Native YAML

Add a `.vt.yaml` or `.vt.yml` file to `[paths].specifications`. See
[`examples/requirements.vt.yaml`](../examples/requirements.vt.yaml) for a
version 1 document. The top-level keys are `format: veritrellis`, integer
`schema_version: 1` and `requirements`. A requirement has `id`, `title`
and optional `description` and `criteria`. A criterion has `id`, `title`
and optional `description`. IDs begin with an ASCII letter and use only
letters, digits, dots, underscores or hyphens.

The importer reports invalid fields, unsupported versions and ID conflicts
before applying changes. Each stored location points to the original ID line.
Other YAML files, including test mappings, are outside this source format.

## Spec Kit

Configure a feature path such as `specs/*/spec.md` in
`[paths].specifications`. The importer recognizes English feature specifications
using the [official template](https://github.com/github/spec-kit/blob/main/templates/spec-template.md).
Use `specs/001-preferences/spec.md#FR-001` to address a functional requirement.
The path keeps repeated IDs in separate features distinct. Stories use
`#story-1` with criterion IDs such as `scenario-1`. Success outcomes keep their
`SC-xxx` IDs under `#success-criteria`. Renumbering a story or scenario changes
its reference. The adapter leaves relationships between functional requirements
and story scenarios unspecified.

## Spec Kitty

Configure `kitty-specs/*/spec.md` in `[paths].specifications`. The importer
supports current mission documents, numbered mission documents and legacy
story-based specifications. Functional requirements, non-functional
requirements and constraints are read from tables, either as top-level
sections or nested under `## Requirements`. The title column becomes the
requirement title and the other named columns are kept in its description.
Stories use `#story-1` with criteria such as `scenario-1`, and success
outcomes keep their `SC-xxx` IDs under `#success-criteria`. Named scenarios
keep their text and heading lines, and appear under `#scenarios` with
identifiers such as `scenario-4.1`. References such as
`kitty-specs/001-preferences/spec.md#FR-001` distinguish IDs across missions.
Only the configured mission specifications are used by this adapter.
[Spec Kitty file structure](https://docs.spec-kitty.ai/api/file-structure/)

## Kiro

Configure `.kiro/specs/*/requirements.md` and `.kiro/specs/*/bugfix.md` in
`[paths].specifications`. Feature references use the requirement number,
such as `.kiro/specs/saved-views/requirements.md#1`, with criteria such as
`1.2` under that requirement. Bugfix references use `#expected` and
`#unchanged`. The current defective behavior is descriptive and excluded
from conformity. Unnumbered bugfix bullets use their position within the
section. The importer supports the English feature and bugfix layouts.
[Kiro specs](https://kiro.dev/docs/specs/)

## BMAD

Configure `_bmad-output/**/*.md` in `[paths].specifications`. The adapter
reads identified requirements from PRDs and refined epics, and reads story
requirements and acceptance criteria from story files and legacy `epics.md`
documents. Requirement references use `<source>#<id>`. Numbered story
headings use `#story-1.1`, standalone story headings use `#story`, and
acceptance scenarios without IDs are numbered within their story. The
adapter retains explicit identifiers and locations. Use test mappings for
coverage links across documents. [BMAD ticket format](https://docs.bmad-method.org/reference/ticket-tree/)

## ZeeSpec

Configure `.spec/*.md` and, optionally, `AGENTS.md` in
`[paths].specifications`. The adapter reads the eight documented dimension
files and CLI exports with the ZeeSpec overview and dimension headings.
References use `<source>#<dimension>`. It imports filled descriptions and
explicit criterion headings or bullets within them. Prose without criteria
remains pending. Identical exported dimensions defer to the adjacent source
files when both are configured. [ZeeSpec CLI format](https://github.com/vishalmysore/zeespec#commands)

## SpecTorque

Configure generated `spec.md` files or save the JSON from SpecTorque
`create --answers` or `discover --json` as `*.spectorque.json` and include
those files in `[paths].specifications`. The adapter reads generated
`Schema: spectorque-1` specifications in English and Spanish. References
use the original artifact path and ID, such as `specs/views/spec.md#FR-001`.
Unlinked acceptance criteria are grouped under `#acceptance`. Identical
direct and embedded copies are imported once. JSON assessments that contain
only metadata and findings are rejected as requirement sources.
[SpecTorque CLI](https://github.com/jayanez/spec-torque/blob/develop/src/cli.ts)

## Pytest runner

For a trusted local verification profile, use `result_format = "pytest"`.
Set `command` to a single Python interpreter with pytest installed, for
example `["python"]` or the absolute path to the project's virtual environment
interpreter. Use the same exact node ID in the test mapping and the profile:

```toml
[profiles.restore-view]
selector = "tests/test_views.py::test_restore[compact]"
command = ["python"]
timeout_seconds = 30
result_format = "pytest"
```

The verifier requires a matching case and checks setup, test and teardown
independently. Expected failures and skips remain pending. A missing case,
a multi-case selection or a fixture error produces `ERROR`. Ambiguous
selections stop after collection. The bridge
uses the local approval policy and removes its temporary result file.

## JUnit XML runner

Use `result_format = "junit-xml"` for tools that write JUnit XML. vt gives each
run a new empty report directory through the `{report_dir}` argument
placeholder and the `VT_JUNIT_REPORT_DIR` variable, then normalizes the single
case whose `classname::name` equals the selector together with the exit status.
See [JUnit XML reports](configuration.md#junit-xml-reports) for outcomes,
limits and per-tool recipes.

## Mutation report runner

Use `result_format = "mutation-json"` for tools that write the mutation testing
report schema, such as Stryker. vt gives each run a new empty report directory
through `{report_dir}` and `VT_REPORT_DIR`, checks that the report covers only
the file or directory named by the selector, and compares killed / (killed +
survived) with `mutation.minimum_score`. An incomplete run or an unknown score
is `ERROR`. The counts and the mutants that point to test gaps are stored with
the evidence. See [Mutation reports](configuration.md#mutation-reports).

## govulncheck runner

The [native Go runner](dependency-scanning.md#go-modules-with-govulncheck) validates the JSON stream against the selected module and stores call evidence and the database timestamp. Offline Docker runs need an image with a local database, toolchain and dependencies.

## OSV-Scanner runner

Use `result_format = "osv-scanner"` for dependency policies. vt reads the
scanner's exit code and JSON report for the lockfile named by the selector,
rejects incoherent output as `ERROR`, and fails findings at or above
`security.minimum_severity`. The normalized scan is stored with the evidence.
See [OSV-Scanner reports](configuration.md#osv-scanner-reports).

## Docker runner

Set `execution_mode = "docker"` and `allow_network = false` under
`[security]`. Set `image` on each profile to the complete local image ID
(`sha256:` followed by 64 lowercase hex characters) from
`docker image inspect --format '{{.Id}}' <name>`. Use a Linux image with
`/bin/sh`, `tar`, and the runner's installed dependencies. VeriTrellis uses a
local Docker socket (Docker Desktop or Docker Engine named pipe on Windows,
`/var/run/docker.sock` elsewhere). It blocks unavailable engines and images.

The approved command runs in `/work`, a temporary copy of the exact Git
archive. Files excluded by Git's `export-ignore` are absent from this copy.
The host workspace and repository metadata are outside the container.
Image pulls are disabled during verification. The existing generic, Go,
pytest, JUnit XML, mutation report, govulncheck and OSV-Scanner result formats can run inside the container. A JUnit XML
command writes to `/tmp/vt-junit`, and vt receives that directory as an archive
on standard output while the command's own output goes to standard error.

## Revision comparison

Use `vt diff [--base <revision>] [--format text|json]` on a clean worktree.
The base defaults to `[git].base_revision` or the first parent if unset.
`files` entries in requirement and criterion mappings are exact
project-relative paths. Source documents, mapping files and mapped pytest
test file paths also contribute explicit links. Unmatched files have
unknown impact.

Declare tasks in any YAML file configured in `[paths].mappings` and reference
their IDs from a requirement or one of its criteria.

```yaml
tasks:
  - id: TASK-101
    title: Normalize search inputs
    source: docs/tasks.md
    files: [src/search.go]
requirements:
  - id: REQ-001
    criteria:
      - id: SC-001
        tasks: [TASK-101]
```

Task IDs are unique across mapping files. Each task needs an ID and a title.
The optional `source` and `files` entries use exact project-relative paths.
`vt requirement` and `vt report` display the task, its paths and the YAML
files that declare and link it. A changed path linked at requirement level
can affect all of its criteria. A path linked at criterion level affects
that criterion. Task links identify potential impact. Verification still
requires evidence from tests or manual reviews.

With `[impact].graph`, changed files are also traced through reverse
dependencies of a project-supplied graph. A criterion whose linked files are
reached becomes an inferred candidate with its dependency path, kept apart
from explicit links. See [dependency graph](configuration.md#dependency-graph).

Run `vt verify --changed --dry-run` to preview the selected checks. Replace
`--dry-run` with `--approve <digest>` to execute the exact ordered batch.
The comparison only confirms a regression when evidence for a comparable
plan changes from passing on the base to failing on the current revision.

## Verification reports

`vt report --format html > ../report.html` exports a standalone browser report
using the same data and `--base` comparison option as Markdown and JSON.
The document includes its own styles and can be opened offline or retained
as a CI artifact. Redirect output outside the working tree to preserve a
clean Git revision for evidence and regression comparison.

`vt report` writes Markdown by default. Use `--format json` for the
equivalent structured data and `--base <revision>` to choose a comparison
base. The report includes requirement and criterion states, mapped checks,
evidence history, and revision comparisons. An unavailable default base
appears as a diagnostic alongside status and evidence.

## Coding agents

Put `vt` on the agent's PATH and install the project skill from the project
root. `vt integrate` writes it to the shared `.agents/skills` location, which
most agents read. Repeat `--agent` for agents with their own directory, such
as `claude-code` or `thinkrail` (`.claude/skills`), `kiro`, `continue` and
`trae`. See [vt integrate](cli/integrate.md) for the full list.

Each copy has a `.veritrellis-skill.json` manifest with the hash of every
installed file. A later release updates files that still match the manifest,
or a SKILL.md installed by v0.4.0 or earlier, and refuses to touch local
edits unless `--force` is given. `vt integrate --check` reports missing,
outdated or edited copies without writing.

`SKILL.md` keeps the daily workflow short, and `references/` holds setup,
runner, release and MCP details that the agent opens only when needed. The
skill guides agents to add a test selector under the scenario's
`criteria[].tests` in a configured YAML mapping and match it to a profile
in `veritrellis.toml`. Agents can read the mapping with
`vt requirement --format json <id>` and request JSON from either
verification preview by passing `--dry-run --format json`. A runnable
preview includes its approval digest. After approval, run the same
verification selection with `--approve <digest>` and read current
evidence with `vt report --format json`.

## Local MCP server

Launch `vt mcp serve --project /absolute/path/to/project` over stdio.
Use absolute executable and project paths when the client has a different PATH
or working directory. Without `--project`, the server uses its working
directory. Initialize the project and import its requirements through the CLI
before querying it.

The server starts even when the project is missing or not initialized. It
still lists its tools, and each query returns an error that explains how to
fix the project path. This lets clients and directory indexers inspect the
server before a project exists.

For Claude Code, run the following command. Claude Desktop and other clients
that use an `mcpServers` file accept the JSON entry shown in the
[README](../README.md#coding-agents-and-mcp).

```sh
claude mcp add veritrellis -- vt mcp serve --project "/absolute/path/to/project"
```

For Codex, run the following command or configure the same executable and
arguments in a trusted project's `.codex/config.toml`.

```sh
codex mcp add veritrellis -- vt mcp serve --project "/absolute/path/to/project"
```

For OpenCode v2, add the following entry to the project's `opencode.json`.

```json
{
  "mcp": {
    "servers": {
      "veritrellis": {
        "type": "local",
        "command": ["vt", "mcp", "serve", "--project", "/absolute/path/to/project"]
      }
    }
  }
}
```

| Tool | Inputs |
|---|---|
| `get_project_status` | Optional `summary` |
| `list_requirements` | Optional `state` filter, `limit`, `cursor` and `summary` |
| `get_requirement_details` | Imported requirement `id` |
| `list_failed_verifications` | None |
| `get_requirement_coverage` | Imported requirement `id` |
| `get_affected_requirements` | Array of explicit project-relative `paths` |
| `get_latest_evidence` | Requirement `id` and optional `limit` |
| `get_verification_trend` | Optional `limit` of revisions, from 1 to 100 (default 10), and `summary` |
| `get_flaky_checks` | None |

Every tool declares `readOnlyHint`, `idempotentHint`, `destructiveHint: false`
and `openWorldHint: false`, and has a display title. The server reports the
`vt` release version.

`summary` returns requirement states and counts without criteria, files or
tasks; `get_requirement_details` keeps the full data. `list_requirements`
returns pages of 50 requirements by default (`limit` from 1 to 200) in a
stable order, with `total` and an opaque `next_cursor`. A cursor is bound to
the revision, the state filter and the requirements it was issued for, and is
rejected after any of them changes. Without `summary`, `get_project_status`
still returns the full status in one response. `get_verification_trend` also
accepts `summary`, which keeps each revision's counts, gaps, scope changes,
regressions and recoveries without its per-requirement states and evidence IDs.
`get_flaky_checks` returns the JSON of `vt history --flaky` without `--all`:
counts for every group and only the flaky, unconfirmed and errored checks with
their evidence IDs.

Queries use existing mappings and evidence. Impact uses explicit links and
returns unmatched paths separately. Current status depends on the revision
and executable environment visible to the MCP process. Docker evidence
remains available in history. Current Docker status requires the runtime
checks in `vt status`. Test execution and evidence registration use the CLI.

With `mcp.allow_verification_requests = true`, `request_verification` stores a
request with its commit and the fingerprint of each selected operation, without
resolving executables or Docker images. `vt requests` resolves the plans in the
person's environment, checks that they still are the requested operations and
shows an approval digest. Requests select profiles with the rules of `vt verify` and
group compatible checks. The digest covers the resolved groups, and each check
keeps its own outcome. An approved run claims the request in one database
update before the first command starts, so it runs at most once.

Mapping and manual evidence proposals share that store and that claim. A mapping
proposal edits the text of the YAML file at the parsed positions, keeps comments and
layout, and refuses the edit unless the result parses to exactly the old document
plus the proposed links.

See [shared history permissions](history-threat-model.md#shared-history-permissions) for the provider role matrix, agent defaults and current limits.
