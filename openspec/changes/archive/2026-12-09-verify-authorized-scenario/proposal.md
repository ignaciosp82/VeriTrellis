## Why

The CLI can show test links, but it does not yet execute them or store results
for an analyzed revision.

## What Changes

- Preview and approve one configured check for a mapped criterion.
- Run the approved command in a trusted local project.
- Record normalized historical evidence and show it with the criterion.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `safe-execution`: require approval of the concrete execution plan.
- `evidence`: keep the result associated with the checked revision.

## Impact

CLI, local profiles, Git checks, process execution, and a SQLite migration.
Isolated runners, pytest result parsing, and conformity calculation follow.
