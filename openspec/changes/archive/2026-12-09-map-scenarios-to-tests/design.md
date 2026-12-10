## Context

SQLite stores requirements and criteria from OpenSpec. Their external IDs
are stable when a scenario title changes.

## Goals / Non-Goals

- Resolve explicit links through the CLI and show their source file.
- Distinguish criterion links from requirement-level links.
- Do not infer links from test names or execute test selectors.

## Decisions

- Keep the YAML files as the source of truth for the links. Read them for
  each query, while SQLite remains the source of imported requirement details.
- Address items by external ID, or by `local:<row-id>` when no external ID
  was provided by the source. Criterion IDs are scoped to their requirement.
- Treat selectors as opaque data. Reject configured mapping paths outside
  the project, malformed files, and unknown criteria on the queried requirement.

## Risks / Trade-offs

A mapping declares intent. The query cannot establish whether the test is
present or passing until a runner has executed it.
