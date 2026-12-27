## Context

Reuse the deterministic Go and JUnit checks from #144.

## Decisions

Pair five fresh workspaces with immediate repeats. Use wait4 for CPU time and maximum individual RSS including waited children, avoiding polling errors on short commands. Check imported selections and per-check outcomes separately from timing.

## Risks

Filesystem caches and runner load can vary. Report ranges and reserve storage parity for #157.
