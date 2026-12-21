## 1. Storage
- [x] 1.1 Add schema 10 with criterion, time and ID indexes on automated and manual evidence

## 2. Readers
- [x] 2.1 Read automated and manual evidence for batches of criteria in index order
- [x] 2.2 Read the history of all requirements together in status

## 3. Validation and documentation
- [x] 3.1 `TestEvidenceLookupIndex`: query plans before and after the upgrade, newest-first order with ties, unchanged history and read-only schema 9 reads
- [x] 3.2 `TestBatchedHistory`: several batches and a criterion without evidence match single-criterion reads
- [x] 3.3 `BenchmarkEvidenceHistory` and end-to-end `vt status` timings, write overhead and size recorded in design.md
- [x] 3.4 Map EVD-006-04 in specs/test-mappings.yaml and add its profiles
- [x] 3.5 Document schema 10 in docs/data-model.md and docs/stability.md
- [x] 3.6 Merge the delta into openspec/specs and archive the change
