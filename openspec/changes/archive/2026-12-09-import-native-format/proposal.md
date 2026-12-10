## Why

Projects need an explicit, versioned way to exchange requirements and criteria
without adopting a provider's Markdown conventions.

## What Changes

- Discover native VeriTrellis YAML files from configured specification paths.
- Validate the format marker, version and document structure before previewing
  or applying an import.
- Preserve requirement and criterion IDs and their source lines.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `requirements-import`: define the native structured input contract.

## Impact

Source discovery, native YAML validation, CLI tests and a sample document.
The YAML mapping format and SQLite schema are unchanged.
