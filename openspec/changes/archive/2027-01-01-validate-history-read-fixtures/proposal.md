## Why
The #247 benchmark accepts changed selectors and exit codes outside BEN-1.
## What Changes
Verify deterministic fields for all seeded rows before accepting read samples.
## Impact
Benchmark tooling only. Keep the production schema unchanged.
