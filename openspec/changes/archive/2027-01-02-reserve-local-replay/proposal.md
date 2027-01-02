## Why
Concurrent local verification processes can select the same report directory and one fails before launching.
## What Changes
Reserve a fresh directory before announcing its path. Retry only occupied numbers.
## Impact
Local JavaScript pilot and CI-010-01. No provider template or binary changes.
