## Why

Projects can maintain their requirements in ordinary Markdown without a
tool-specific capability layout.

## What Changes

- Discover generic Markdown via the project-relative `[paths].specifications`
  configuration.
- Import identified Markdown requirements and acceptance criteria through the
  same preview-and-apply workflow as OpenSpec.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `requirements-import`: define the supported Markdown conventions.

## Impact

Discovery, Markdown parsing, and the shared import and source-validation
paths. The database schema is unchanged.
