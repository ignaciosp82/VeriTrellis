## Context

Discovery already supports OpenSpec capabilities and configured Markdown
paths. A native document feeds the same requirement and criterion model.

## Goals / Non-Goals

- Support native schema version 1 with explicit IDs and optional descriptions.
- Preserve the file and ID line for each imported entity.
- Leave mapping configuration and provider-specific formats independent.

## Decisions

- Recognize configured files ending in `.vt.yaml` or `.vt.yml`. Require
  `format: veritrellis` and the integer `schema_version: 1`.
- Use one YAML document with a requirements list. Each requirement has an
  ID and title, an optional description and an optional criteria list. Criteria
  have an ID and title and an optional description.
- Reject unknown or duplicate keys and unsupported versions before any writes.
  Reuse the shared import plan for item ID conflicts and reimports.
