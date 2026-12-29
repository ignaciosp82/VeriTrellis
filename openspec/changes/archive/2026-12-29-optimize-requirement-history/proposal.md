## Why

#247 targets cold SQLite reads for a single requirement. The existing path materializes detailed evidence and bodies that the history output never displays.

## What Changes

Read a smaller projection for requirement history while preserving validation and legacy compatibility.

## Impact

Read-only local history and its benchmarks. No new indexes, migration or output formats.
