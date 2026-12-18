## Why

`vt verify --all` starts the profile command once per criterion, even when many criteria map to the same profile on the same snapshot. The command, environment and selector are identical, so every repeat gives the same outcome. In VeriTrellis's own CI, 157 checks use only 61 distinct commands: 75% of the self-verification time (about 4 of 5.5 minutes, measured on 2026-12-18) re-runs a command that already ran, for example one Go test 16 times at 7 s each.

## What Changes

- An approved batch (`vt verify --all` and `vt verify --changed`) runs each distinct check command once and reuses its outcome for every other plan of the batch with the same profile, snapshot, command, environment, selector, result format, timeout and Docker plan.
- Every criterion still receives its own evidence record, with the outcome, exit code and duration of the shared run. Approval, preview, clean-worktree and revision checks are unchanged and still run for every plan.
- Runs are never reused across batches or by single-check `vt verify`.
- The batch output ends with `Ran N distinct check commands for M checks.`
- CI installs the prebuilt OSV-Scanner release binary, verified by its SHA-256, instead of compiling it with `go install` (about 80 s per run).

## Capabilities

### Modified Capabilities

- safe-execution: an approved batch runs each distinct check command once.

## Impact

`internal/project/verify.go` (shared runs), `cmd/vt` (batch and changed execution, summary line), `docs/cli/verify.md`, `.github/workflows/ci.yml`, a new test and mapping for EXE-007-03. No database schema or approval digest change.
