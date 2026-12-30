## Why
#249 profiles show that one template accounts for 98.8% of projected payload bytes across 100 runs.

## What Changes
Avoid repeated transfers of the same verified template within an isolated read transaction. Continue to load and check every fact, reference, manifest, byte count and relational link.

## Impact
Internal sequential reader only. No schema or CLI changes.
