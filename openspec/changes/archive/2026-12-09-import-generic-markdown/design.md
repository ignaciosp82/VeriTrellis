## Context

The CLI currently imports OpenSpec capabilities. The original VeriTrellis
document also contains identified headings and marked examples.

## Goals / Non-Goals

- Import explicitly identified requirements and criteria from Markdown.
- Keep source line numbers and existing import conflict behavior.
- Do not infer obligations from free-form prose or pretend a provider-specific
  format is supported by this importer.

## Decisions

- Accept project-relative Markdown paths and globs, including whole-segment
  `**` for recursion. Continue discovering current OpenSpec capabilities
  automatically and give their canonical paths precedence over generic paths.
- Recognize `REQ-xxx` and standalone `CA-xxx` headings. Within a requirement,
  accept identified `AC-xxx`, `CA-xxx` and `SC-xxx` criteria as nested
  headings or list items.
- Ignore headings in fenced code and content between ignore/resume markers.
  Keep the source path and line for each imported entity.
