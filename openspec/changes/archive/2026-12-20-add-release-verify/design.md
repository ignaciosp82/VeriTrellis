## Context

`GenerateReport` evaluates current evidence at the clean worktree commit and,
with an explicit base, compares every mapped check with the base. `vt gate`
evaluates a policy over that report. Evidence counts as current only when it
was recorded at the evaluated commit with a matching plan, so a candidate can
only be judged from its own checkout.

## Decisions

- **Target is the checkout.** `--target` defaults to HEAD and must resolve to
  the clean worktree commit; another commit is a command error that asks to
  check it out. Judging a commit that is not checked out would need the
  specification and configuration of that commit and is left out.
- **Names and commits.** Both the base and the target are reported with the
  name given (tag, branch, SHA) and the resolved commit. The base must be an
  ancestor of the target and differ from it.
- **Reuse the gate.** The release policy is a gate policy. Rules it omits
  default to `minimum_verified_percentage = 100` and `maximum_regressions = 0`,
  so a release without a policy is strict and a policy can relax a threshold
  or add a dated exception without a new format.
- **Missing evidence blocks.** A pending criterion (no mapped test, no current
  result, a blocked or unprofiled check, a pending manual review) is listed
  with its reason and makes the release INCOMPLETE, even when a rule is waived.
  An empty project is INCOMPLETE too.
- **Rejection wins.** A failed policy rejects. When evidence is missing but the
  failing requirements already keep the verified share below the minimum, the
  release is REJECTED as well, since more evidence cannot fix it; an active
  exception on that rule prevents this.
- **Links.** Every current record is listed with its commit, profile, author
  or bundle signer and report anchor. `--report-url` (same validation as
  `vt badges`) prefixes anchors to make links into the HTML report.
- **Exit codes.** 0 APPROVED, 1 REJECTED, 2 INCOMPLETE, 3 command error,
  matching `vt gate`.

## Risks

A project that relied on `vt gate` with a lower threshold gets the strict
defaults for any rule its policy omits; the CLI page says so. The command does
not execute checks, so CI must record or import the candidate's evidence first.
