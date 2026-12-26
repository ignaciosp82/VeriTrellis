## Why

Attaching every requirement repeatedly scans all mappings during status and release checks. [#227](https://github.com/ignaciosp82/VeriTrellis/issues/227)

## What Changes

Build an ordered index per document at load time. Keep the original documents for edits and preserve validation order even on malformed inputs.

## Capabilities

Existing specifications apply without changes to observable behavior.

## Impact

In-memory lookups only. No configuration or storage migration.
