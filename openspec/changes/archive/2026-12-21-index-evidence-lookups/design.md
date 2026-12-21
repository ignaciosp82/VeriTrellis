## Context

`readEvidence` and `readManualEvidence` ran `WHERE criterion_id = ? ORDER BY recorded_at DESC, id DESC` once per criterion. Without an index on `criterion_id`, each query scanned the whole table and sorted the matches in a temporary B-tree. With 1,000 criteria that is 2,000 full scans per `vt status`.

## Decisions

- **One composite index per evidence table.** `(criterion_id, recorded_at DESC, id DESC)` matches the filter and the order exactly, so SQLite searches the index and reads rows already ordered. The plan for both lookups is checked in `TestEvidenceLookupIndex`.
- **`CREATE INDEX IF NOT EXISTS`.** The step only adds indexes, so it is safe to repeat and needs no data rewrite.
- **Batched reads.** Readers take a list of criteria and query `criterion_id IN (...) ORDER BY criterion_id, recorded_at DESC, id DESC` for up to 500 at a time, well below SQLite's parameter limit, then hand each row to its criterion. SQLite walks the IN list in index order, so no sort is needed either. Status collects the criteria of all requirements and reads them together.
- **No reader changes for older schemas.** Column selection by schema version stays as it was. A schema 9 database read by a read-only command gets the same results; batching alone already removes most of the per-criterion cost there.
- **Not done here.** Trend, flaky and release reads have their own queries and issues (#98, #99). Row decoding now dominates the remaining time.

## Measurements

Linux container, 4 vCPU, `go test -bench BenchmarkEvidenceHistory` and the `vt` binary built from main and from this change.

| Case | Before | After |
| --- | --- | --- |
| Read history, 1,000 criteria, 20,000 automated + 20,000 manual, schema 9 | 2.42 s (per criterion) | 0.12 s (batched) |
| Same, schema 10 | 0.12 s (per criterion, indexed) | 0.10 s (batched, indexed) |
| Read history, 5,000 criteria, 100,000 automated + 20,000 manual, batched | 0.51 s without index | 0.26 s with index |
| `vt status --format json`, 1,000 manual criteria, 20,000 reviews | 2.18 s | 0.36 s, identical output, before and after the upgrade |
| Queries per status, 1,000 criteria | 2,000 evidence queries | 4 |
| 2,000 single-row inserts | 1.63 s | 1.66 s |
| Database pages for 40,000 synthetic small rows | 1,020 | 1,454 |

Write overhead is within noise. The indexes add about 40 % with these deliberately small rows; real rows carry commands, fingerprints and scan summaries, so the relative growth is smaller.

## Risks

- Older releases refuse a schema 10 database. This is the documented no-downgrade rule; release notes must mention it.
