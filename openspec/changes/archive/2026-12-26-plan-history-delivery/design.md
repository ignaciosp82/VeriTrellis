## Context

Review for [#209](https://github.com/ignaciosp82/VeriTrellis/issues/209) at 085162d. Checked with `go list -deps ./...` and `go list -f '{{.ImportPath}} {{.Imports}}' ./...`. Direct production imports within the module are:

| Package | Imports | Responsibility |
| --- | --- | --- |
| cmd/vt | localmcp, project, requirements | CLI dispatch and presentation |
| internal/localmcp | project | Protocol, access checks and pagination |
| internal/project | requirements | Configuration, plans, execution, evidence, SQLite and status evaluation |
| internal/requirements | None within the module | Requirement definitions and parsing |

### Existing paths

- **Verify** — In `internal/project/verify.go`, `executeVerification` groups plans. Inside a write transaction, `executeGroup` rechecks plans, runs one command or Docker invocation, checks the clean revision, migrates and inserts one verification_evidence row per check using `forCheck`. A process outcome alone cannot identify each criterion result.
- **Status** — In `internal/project/status.go`, `ProjectStatus` calls `projectStatus`. The path through `readProjectRequirements` and `readCheckedRequirements` opens SQLite read-only and checks schema and evidence in a read transaction. After the read, `evaluateProjectStatus` applies mappings, profiles and matching rules. Keep optional scope checks and revision filters in the same snapshot as the evidence.
- **MCP** — In `internal/localmcp/server.go`, status pages use `project.ReadOnlyStatus` and `ReadOnlyStatusToken`. The shared status path disables Docker probing. Preserve page invalidation, permission checks and reads without writes, migrations or command execution.

## Goals / Non-Goals

Preserve attempt identity, atomic attribution, historical scope, legacy evidence and current CLI and MCP semantics. No storage implementation, protocol changes or remote access in this review.

## Decisions

1. Keep orchestration and policy in project for #146–#150. Keeping SQL inline preserves transaction ordering and costs little today, but would duplicate matching and approval rules if each provider implemented the whole workflow.
2. For #152, specify narrow operations for writing one complete attempt and reading a consistent project-scoped snapshot. Project determines identity, revision, scope, provenance, authority and currentness. Storage enforces project keys, atomicity, uniqueness and version checks. Preserve separate retries even when immutable artifacts match. Never deduplicate across projects.
3. Start with a project-local SQLite adapter. If #210 demonstrates a need to extract it, put shared fact types in a leaf package. A project import of a provider that imports project for plan types would form a cycle. Keep SQL connections and transport types out of the contract. Record the chosen transaction and migration strategy under #211.

## Risks / Trade-offs

The current write lock spans process execution. Measure contention in #213 before changing its duration. Moving execution outside the transaction could admit a stale plan or revision. Require revalidation and concurrent-writer tests before such a change. Do not retry an external command merely because a write failed.

Run #158 before freezing the schema. Minimize captured data immediately, preserve legacy provenance without granting trust and defer remote exchange until authorization, redaction and key lifecycle tests pass.

## First independent change

Start #206 with a grouped fixture that runs once and produces one passing and one failing case. Assert exact criterion attribution and distinct persisted rows, then retry and confirm the earlier rows remain. Use #205 to inject a migration failure and verify the original database remains readable before #154. Compare status, history, trends, flaky checks and read-only MCP results before and after migration. Keep the old database recoverable until parity is established.
