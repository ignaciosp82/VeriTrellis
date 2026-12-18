## Context

Evidence rows carry the commit they were recorded on. `import_membership` stores the requirements and criteria imported at a clean revision. `vt diff` decides comparability by rebuilding the current verification plan for both revisions.

## Decisions

- **Ancestry.** `git log --first-parent --max-count=n HEAD` selects one deterministic path. Merged branches contribute through their merge commit only. Default limit 10, maximum 1000. The command does not require a clean worktree because it executes nothing and reads only committed history.
- **Scope.** A revision uses its own import snapshot. Without one it inherits the scope of the previous revision on the path. Revisions before any snapshot use the currently imported set and say so (`scope: current`). Additions and removals compare the scopes of consecutive revisions. A criterion is listed on its own only when its requirement stays in scope.
- **Observed outcome.** The trend uses the outcome recorded at each revision, not the current plan. Re-matching against today's plan, as `vt diff` does, would erase older history whenever a criterion text or profile changes. Imported evidence counts like local evidence.
- **Repeated attempts.** The latest attempt of each check (selector and profile) and the latest manual review of each criterion decide, so retries never inflate counts.
- **States.** As in `vt status`, only FAILED fails and only PASSED verifies. A criterion is FAILED if a deciding attempt failed, VERIFIED if all deciding attempts passed, unverified but observed if one was skipped, timed out or errored, otherwise without evidence. A requirement is FAILED if any criterion failed, VERIFIED if every criterion in scope is verified, PARTIALLY_VERIFIED if some evidence exists, otherwise NO_EVIDENCE. A revision where every requirement lacks evidence is a gap.
- **Transitions.** REGRESSION (not failed to failed) and RECOVERY (failed to not failed) compare adjacent revisions only, and only when both have evidence for the requirement. No outcome is inferred across a gap.

## Risks

- A revision verified with `vt verify --changed` shows unselected requirements without evidence. This is intentional: the trend reports what was observed.
- The outcome recorded at a revision may come from a configuration that no longer exists. `vt history <id>` and `vt diff` remain the tools for current comparability.

## Outside this change

Trend charts in the HTML report, an MCP tool, non-first-parent paths, inferring outcomes across gaps and deleting old runs.
