## Context

Requirements, criteria, and configured test links are inspectable by ID.
This change exercises one complete check for the project's own import test.

## Goals / Non-Goals

- Verify one mapped generic check on a clean Git revision.
- Require approval bound to the exact plan.
- Keep evidence available as history. Aggregated requirement status is outside
  this change.

## Decisions

- Use `vt verify --requirement <id> --criterion <id> --profile <name> --dry-run`
  to display the command and approval digest. `--approve <digest>` authorizes
  that plan. Include the revision, profile, executable and its hash, selected
  criterion, mapping, platform, and filtered environment in the digest.
- Accept only a profile explicitly configured for trusted local execution with
  network access allowed. Block profiles that need unavailable isolation or
  deny network access. Pass a fixed allowlist of environment variables.
- Require a clean Git worktree before and after the check. Exclude only the
  project's untracked VeriTrellis SQLite state and its sidecars from this check.
- Record command arguments, outcome, duration, exit code if available, revision,
  and fingerprints. Discard raw logs. For Go's JSON result format, parse bounded
  stdout in memory and require a matching terminal event for the selected test.

## Risks / Trade-offs

Local checks have the permissions of the invoking user. A timeout stops the
launched process, while descendant containment needs an isolated runner. Only
trusted tests are eligible for this first runner.
