## Why
In #273 the offline replay depends on the host umask and executable mode.
## What Changes
Stage temporary inputs for the unprivileged user and exercise restrictive permissions in CI.
## Impact
IMP-004 acceptance tooling and the EVD-046-01 CLI usage hint change. Preserve isolation and installed file modes.
