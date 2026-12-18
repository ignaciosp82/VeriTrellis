## Context

`ExecuteVerification` re-prepares the plan, checks the approval, runs the command inside a database transaction, checks that the worktree is still clean at the approved revision and inserts the evidence. Batch commands call it once per plan.

## Decisions

- **Run key.** Two plans share a run when profile, root, revision, selector, command, executable hash, environment (values and hash), platform, result format, timeout and Docker plan are equal. The criterion is not part of the key because it does not reach the command. The selector stays in the key because result normalization (go test JSON, pytest, JUnit) depends on it. The key is computed from the freshly re-prepared plan, not from the preview.
- **Scope.** A `SharedRuns` value lives for one batch only. Single-check verification and later batches always run the command again, so re-running a batch is still a fresh observation.
- **Everything else per plan.** Approval comparison, plan re-preparation, clean-worktree and revision checks and the evidence insert still happen for each plan, so a plan that changed after approval is still blocked even if its run could be reused.
- **Evidence.** The reused record copies outcome, exit code and duration of the shared run. No schema change; the summary line makes the sharing visible.
- **Failures are shared too.** A failing, timed-out or erroring run is reused like a passing one. A Docker run that returns an error (engine unavailable) is not stored and aborts the batch as before.
- **OSV-Scanner in CI.** Download `osv-scanner_linux_amd64` v2.8.0 from the GitHub release and check its SHA-256 against a value pinned in the workflow, instead of `go install`, which compiled it from source on every run.

## Risks

- A check whose outcome depends on running once per criterion would hide that. Commands receive no criterion information, so such a dependency is not possible through the plan.
