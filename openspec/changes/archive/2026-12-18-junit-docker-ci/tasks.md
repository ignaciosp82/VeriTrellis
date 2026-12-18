## 1. Runner

- [x] 1.1 Resolve `{report_dir}` in Docker `junit-xml` commands and test it.

## 2. Verify

- [x] 2.1 Add the container JUnit check and its Docker-only mapping.
- [x] 2.2 Add the `docker-junit` profile to `scripts/self_verify.py --docker` and fail on reports in the worktree.
- [x] 2.3 Confirm the job fails without the report directory (`ERROR`) and with the directory inside the worktree (`FAILED`).

## 3. Document

- [x] 3.1 Update the implementation plan and DESIGN 13.16.
- [x] 3.2 Merge the delta into `openspec/specs/safe-execution` and archive the change.
