## 1. Reads
- [x] 1.1 Let the batched evidence readers take optional revisions
- [x] 1.2 Read only base and target evidence in `VerifyRelease`

## 2. Validation
- [x] 2.1 `TestReleaseHistoryReads`: only base and target records are read, newest first
- [x] 2.2 `TestReleaseVerification`: unrelated automated and manual history leaves the assessment JSON unchanged; compared once with the previous full read
- [x] 2.3 `BenchmarkReleaseHistory`: rows, time and allocations with a growing unrelated history
- [x] 2.4 Map REL-001-05 and add its profile
- [x] 2.5 Merge the delta into openspec/specs and archive the change
