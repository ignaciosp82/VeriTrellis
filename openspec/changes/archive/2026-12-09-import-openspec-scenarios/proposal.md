## Why

The first verification flow needs requirements and criteria from a real project.
VeriTrellis already maintains requirements in OpenSpec, so its own specifications
exercise the first importer against representative artifacts.

## What Changes

- Discover OpenSpec capability specs with `vt scan`.
- Preview and apply OpenSpec imports with `vt requirements import`.
- Persist requirement and scenario identities, content, and source locations.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `requirements-import`: Define how the scanner finds current OpenSpec specs
  and how the CLI previews and applies the import.

## Impact

CLI discovery and import, a SQLite migration, and end-to-end CLI tests.
Importers for the other supported formats remain outside this change.
