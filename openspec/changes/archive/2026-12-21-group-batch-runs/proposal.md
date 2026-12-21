## Why

Issue #117: `vt verify --all` on a synthetic project with 5,000 criteria and only 2 distinct check commands took about 33 minutes. The commands ran twice in total, but every check prepared its plan again from scratch before reusing the shared outcome: two Git worktree inspections (five Git processes each), a full parse of every specification source and of the mapping files, and a read of the criterion's whole evidence history, each inside its own write transaction. The cost per check grew with the project and with the history, so the batch was quadratic.

## What Changes

- A batch groups its approved plans by shared run. Before the command of a group starts, VeriTrellis loads one project snapshot (clean commit, active criteria with mapped tests, parsed sources, resolved profiles) and prepares every plan of the group again from it. If any plan changed after approval, the command does not start and nothing is recorded; the error names the plan that changed.
- After the command, the revision is checked once and every plan of the group is recorded in the same write transaction that ran it. Each criterion still gets its own evidence record with its own plan hash and context.
- Batch planning (`PrepareAllVerification`) uses the same snapshot and no longer reads evidence history, which plans do not use.
- A single `vt verify` keeps its previous path.

## Capabilities

### Modified Capabilities

- safe-execution: new scenario EXE-007-04.

## Impact

`internal/project/verify.go`, `internal/project/batch.go`, `internal/project/status.go`, `cmd/vt/batch.go`, `cmd/vt/diff.go` (`NewSharedRuns` takes the batch plans), new `cmd/vt/batch_groups_test.go`, `specs/test-mappings.yaml`, `specs/verification.toml`, `docs/cli/verify.md`. No schema, CLI flag, output or JSON change.
