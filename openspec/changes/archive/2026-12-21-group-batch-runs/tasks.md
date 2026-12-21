## 1. Execution
- [x] 1.1 Load one verification snapshot shared by batch planning and shared runs
- [x] 1.2 Group the plans of a shared run, prepare them again before the command and record them in one transaction
- [x] 1.3 Plan batches without reading evidence history

## 2. Validation
- [x] 2.1 `TestBatchRunGroups`: a changed plan blocks its whole shared run before the command starts; the group runs once, records every plan and matches a single check's record
- [x] 2.2 `TestSharedBatchRuns`, `TestApprovedVerification` and the full suite still pass
- [x] 2.3 Measure 500 and 5,000 checks before and after
- [x] 2.4 Map EXE-007-04 and add its profile
- [x] 2.5 Merge the delta into openspec/specs and archive the change
