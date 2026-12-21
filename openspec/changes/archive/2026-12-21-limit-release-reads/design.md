## Context

`VerifyRelease` called `readCheckedRequirements`, which read every evidence record of every active criterion, then built a full report and comparison. Every consumer of that history in the assessment selects records by revision: status counts evidence at the target as current, `compareRevisions` and `latestComparable` look for records at the base and the target, and `separateVerifiedScope` matches base records. The report's historical evidence lists and counters are not part of the assessment.

## Decisions

- **Filter in SQL.** `readHistories`, `readEvidence` and `readManualEvidence` take optional revisions and add `AND revision IN (...)` to each batch. Without revisions they read everything, so status, gates, reports and bundles are unchanged.
- **Base and target commits.** The filter uses the resolved commits, not the names the caller gave, which is what the evidence stores.
- **No new index.** An index on `(criterion_id, revision)` or `(revision)` was tried; SQLite kept the schema 10 criterion index, so a schema change would not help. Elapsed time still grows slowly with history because SQLite visits each criterion's index entries, but the rows decoded and the memory allocated stay constant.
- **Reference behavior.** `TestReleaseVerification` now adds 200 automated and 200 manual records at unrelated revisions, older and newer, passing and failing, and expects identical assessment JSON apart from evaluation time. The JSON was also compared with the previous full read on the same database and was identical.

## Measurements

`BenchmarkReleaseHistory`, 1,000 criteria with one automated and one manual record at each of base and target, Linux container with 4 vCPU.

| Unrelated records | Before | After |
| --- | --- | --- |
| 0 | 10 ms, 4,000 rows, 3.0 MB | 11 ms, 4,000 rows, 3.0 MB |
| 40,000 (20,000 automated + 20,000 manual) | 97 ms, 44,000 rows, 39 MB | 35 ms, 4,000 rows, 3.0 MB |
| 200,000 | 430 ms, 204,000 rows, 164 MB | 130 ms, 4,000 rows, 3.0 MB |
