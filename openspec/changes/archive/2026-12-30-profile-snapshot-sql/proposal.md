## Why
#249 still misses 500 ms for complete snapshot replay. Measure SQL and Go costs before changing storage.

## What Changes
Profile the existing benchmark and document the measurement boundaries and results.

## Impact
Internal snapshot reader and profiling tools. No schema or CLI change.

## Follow-up from profiling
The temporary SQL probe indicates avoidable materialization. Optimize bounded projections only if the paired runs support it. Retain the same schema, CLI and validation behavior. This expands the diagnostic study to include the reader.
