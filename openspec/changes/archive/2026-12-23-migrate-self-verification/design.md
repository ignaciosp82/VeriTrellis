# Design

## Context

The previous configuration selected 312 checks and ran 141 distinct commands. `vt profiles migrate --change-arguments` can move the 92 standalone Go profiles into one group, but it keeps a named entry for each test and does not group runs.

## Goals / Non-Goals

Need only a mapping for a new Go test, start one process per package and keep coverage, outcomes, gates and badges comparable. Performance figures belong to #144.

## Decisions

- Use `match_prefix` instead of 92 named entries. The migration command keeps names so that users do not lose their profile history. This database is disposable, so nothing depends on those names.
- Keep the nine different timeouts as named checks. They run in their own groups.
- Give `cmd/vt` a shared limit of 480 seconds, because its 56 grouped tests took under three minutes together on a 4 core machine. `internal/` keeps 120 seconds, and its largest package takes about 10.
- Run a parent that still has standalone Go profiles with the proposed `veritrellis.toml`. Its Go commands named `./cmd/vt` and the new ones name the import path, so without this every Go check would lose its base result once. Only this transition is covered. Later changes to a profile are compared as any project would see them.

## Risks / Trade-offs

Tests of a package share a process, so a crash can cost the results of its siblings. They are then reported as errors, never as passes. The parent of this change is verified through the new profiles; its results with the old ones are in the CI run of main at 0260020.

## Comparison

Both configurations select the same 312 pairs of criterion and test, with none blocked or excluded. The new one runs 33 distinct commands. The 257 Go checks passed in 7 of them.
