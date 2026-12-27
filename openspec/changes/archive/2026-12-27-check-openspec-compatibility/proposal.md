## Why

Issue #220 needs an independent check that the Go fixture assumptions still match the upstream OpenSpec parser.

## What Changes

Validate a small document with the pinned CLI in CI and compare both parsers against the same expected IDs.

## Capabilities

### New Capabilities

None. Adds CI coverage only.

### Modified Capabilities

None. The importer and normal Go tests stay unchanged.

## Impact

A CI step uses Node and npm. Local Go tests require no OpenSpec installation.
