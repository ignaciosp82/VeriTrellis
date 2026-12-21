## Why

Ship the performance work for large projects, native govulncheck results and conclusive gates in v0.9.0, built with Go 1.27.5. The v0.8.0 binaries were built with Go 1.27.2, before two Go security releases.

## What Changes

Review main, fix what the review finds and validate the official candidate against v0.8.0. Exercise the JavaScript regression and recovery before promoting the same commit. Update the downstream pins, receipts and release documentation.

## Capabilities

The existing distribution and CI scenarios apply without new requirements.

## Impact

GitHub Releases, downstream templates and recorded verification evidence. The database moves to schema 10, which earlier versions refuse.
