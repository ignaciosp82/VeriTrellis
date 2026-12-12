## Why

CI checks Docker unavailability but leaves the successful isolation scenario without current evidence.

## What Changes

- Run EXE-006-01 against a real Linux Docker engine using a pinned image and retain the evidence.

## Capabilities

### Modified Capabilities

- `ci-self-verification`: include a dedicated Docker verification run.
