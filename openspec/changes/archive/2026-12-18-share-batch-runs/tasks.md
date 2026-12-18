## 1. Shared runs
- [x] 1.1 Add a per-batch `SharedRuns` with a run key built from the re-prepared plan
- [x] 1.2 Use it in `vt verify --all` and `vt verify --changed`, and print the distinct-run summary
- [x] 1.3 Keep approval, worktree and revision checks and the evidence insert per plan

## 2. CI
- [x] 2.1 Install the prebuilt OSV-Scanner binary with a pinned SHA-256 instead of `go install`

## 3. Validation and documentation
- [x] 3.1 Test EXE-007-03 (`TestSharedBatchRuns`) and map it with a profile in specs/verification.toml
- [x] 3.2 Document the shared runs in docs/cli/verify.md
- [x] 3.3 Merge the delta into openspec/specs and archive the change
