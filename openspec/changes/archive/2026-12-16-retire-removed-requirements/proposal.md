## Why
A second import in CI counts deleted scenarios as pending, causing false coverage failures.

## What Changes
Preview and apply retirements, preserve history and show removals between imported revisions.

## Capabilities
### Modified Capabilities
- requirements-import: reconcile the active set on every complete import.

## Impact
SQLite storage, active queries, revision comparisons and CLI reports.
