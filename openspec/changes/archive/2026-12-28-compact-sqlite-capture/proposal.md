## Why

#242 measured severe write and space overhead from repeated immutable definitions, selection and per-observation indexes.

## What Changes

Use compact native snapshots for large local groups. Share immutable templates and keep exact observations, links and rollback. Batch the original evidence inserts. Schema 16 can break older readers.

## Capabilities

### Modified Capabilities

- evidence: bounded capture and reconstruction of compact runs.

## Impact

SQLite, local verification, diagnostics, history tests and measurements.
