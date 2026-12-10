## Context

`vt init` creates local configuration and a SQLite database. This change
adds the first requirement source and storage for criteria.

## Goals / Non-Goals

- Import current capability specs and preserve source identity.
- Make imports reviewable and repeatable.
- Change proposals, archives, other source formats, and test mapping are
  outside this change.

## Decisions

- Discover `openspec/specs/**/spec.md` and recognize requirements and scenarios
  from their headings under `## Requirements`.
- A leading identifier such as `IMP-002` or `IMP-002-01` is an external ID.
  For headings without IDs, use the title within its source and parent as the
  source-local identity. Keep the external ID absent in that case.
- Store relative source paths and one-based heading line numbers. Reimport
  updates matching records, preserves existing row identities, and reports
  source conflicts. Absence from a later import does not delete a record.
- Import previews by default. `--apply` authorizes writes after the plan is
  printed. Apply reevaluates conflicts inside the transaction.

## Risks / Trade-offs

- Renaming a heading without an external ID creates a new source-local
  identity. Keep explicit IDs on scenarios referenced by mappings.
