## Why

#249 tracks high latency validating the last 100 complete SQLite snapshots.

## What Changes

Profile native reads against v0.12.0 and reduce repeated work within one read transaction without accepting stale or partial evidence.

## Impact

Internal SQLite reader and benchmark only. No format or CLI changes.
