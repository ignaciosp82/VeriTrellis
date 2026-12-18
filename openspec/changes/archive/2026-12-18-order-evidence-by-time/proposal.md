## Why

The pre-release review of main for v0.5.0 found that an imported bundle can override a newer local result (issue #71). `vt status`, `vt diff`, `vt report`, `vt requirement` and MCP take the latest evidence of a check by database row ID, while `vt evidence import` keeps the exporter's `recorded_at`. Importing an older bundle after a local run therefore makes the older outcome decide, and `vt history --trend`, which orders by `recorded_at`, disagrees with `vt status`. EVD-006-03 requires the latest matching outcome to decide.

The review also found that `vt evidence export --revision <older>` fingerprints the configuration and mappings of the working tree instead of the exported commit, and that import accepts timestamps with any number of fractional digits, which breaks text ordering.

## What Changes

- Automated and manual evidence are read newest first by `recorded_at`, then by row ID, so every command and MCP query uses the same order as `vt history` and `vt history --trend`.
- `vt evidence export` fingerprints `veritrellis.toml` and the mapping files as committed at the exported revision, and fails if one is not committed there.
- `vt evidence import` requires `recorded_at` in the exact millisecond format vt records (`YYYY-MM-DDTHH:MM:SS.mmmZ`).

## Capabilities

### Modified Capabilities

- evidence: new scenarios EVD-008-06 and EVD-008-07.

## Impact

`internal/project/traceability.go`, `internal/project/manual.go`, `internal/project/evidence_bundle.go`, `cmd/vt/portability_test.go`, `docs/cli/evidence-import.md`, `specs/test-mappings.yaml`. No database schema or approval digest change. Local evidence keeps its order because local rows are inserted in time order.
