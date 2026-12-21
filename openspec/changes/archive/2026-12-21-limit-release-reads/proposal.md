## Why

Issue #99 (PERF-05): `vt release verify` read the full automated and manual history of every criterion to assess two commits. The cost grew with every unrelated run, although the assessment only uses evidence recorded at the base and the candidate.

## What Changes

- `VerifyRelease` reads evidence recorded at the base and target commits only. The evidence readers take an optional list of revisions and add `revision IN (...)` to their batched queries.
- Scope checks, the comparison, verified scope changes, gate exceptions, manual and imported provenance and report links are unchanged, because each of them already matched records by one of the two revisions.

## Capabilities

### Modified Capabilities

- release-verification: new scenario REL-001-05.

## Impact

`internal/project/release.go`, `internal/project/status.go`, `internal/project/traceability.go`, `internal/project/manual.go` and the callers of `readCheckedRequirements`, new `internal/project/release_reads_test.go`, `cmd/vt/release_test.go`, `specs/test-mappings.yaml`, `specs/verification.toml`. No schema, CLI or JSON change.
