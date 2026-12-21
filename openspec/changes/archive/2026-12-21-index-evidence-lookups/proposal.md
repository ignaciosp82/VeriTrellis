## Why

Issue #95 (PERF-01): with 1,000 criteria and 20,000 manual reviews, `vt status` took about 2 s, and SQLite reported a full table scan and a temporary sort for every criterion. Every reader lists a criterion's evidence newest first by `recorded_at` and row ID (EVD-006-03, EVD-008-06), but no index serves that order, and status ran two queries per criterion.

## What Changes

- Schema 10 adds `verification_evidence_criterion_time` and `manual_evidence_criterion_time`, indexes on `(criterion_id, recorded_at DESC, id DESC)`. Commands that write upgrade older databases as before.
- Automated and manual evidence are read in batches of up to 500 criteria per query instead of one query per criterion. `vt status` and everything built on it (`vt report`, `vt gate`, `vt badges`, `vt diff`, `vt release verify`, MCP) read all criteria in one pass.
- Order, results and read-only behavior do not change. Read-only commands still read schema 9 databases without upgrading them.

## Capabilities

### Modified Capabilities

- evidence: new scenario EVD-006-04.

## Impact

`internal/project/storage.go`, `internal/project/traceability.go`, `internal/project/manual.go`, `internal/project/status.go`, new `internal/project/evidence_index_test.go`, `docs/data-model.md`, `docs/stability.md`, `specs/test-mappings.yaml`, `specs/verification.toml`. Schema 9 to 10: releases before v0.9.0 refuse an upgraded database (`unsupported schema version 10`), as with every schema change.
