# Design

## Context

Self-verification archives the parent commit and verifies it with its own configuration, then verifies the proposed revision in the same database. Evidence fingerprints include the path of the mapping file that links each test.

## Goals / Non-Goals

Keep every check comparable across the rename. Changing how `vt` fingerprints a moved mapping file is out of scope.

## Decisions

- Resolve the directory separately for each revision, because the parent can have either name.
- Give an older snapshot a copy of its configuration under `verification/` and point its mapping path there. Reading `specs/` directly would work for the parent alone, but the recorded mapping path would differ from the proposed revision and every check would lose its comparison.
- Copy instead of moving, because checks of the older revision still read files from `specs/`.

## Risks / Trade-offs

The snapshot of an older revision is not byte for byte its commit. It already was not, since it only holds selected files and a generated `veritrellis.toml`. The compatibility code can go once no supported comparison starts before this change.
