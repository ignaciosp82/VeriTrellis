## Context

Each result has an approval fingerprint derived from the command, revision,
mapping, criterion, and environment. The current plan can be rebuilt without
executing the command.

## Goals / Non-Goals

- Filter out inapplicable evidence before evaluating status.
- Report actionable pending checks and stable metrics.
- Do not infer implementation completion or evaluate manual reviews yet.

## Decisions

- Rebuild the plan for each recorded profile against the current context.
  Use the newest matching evidence per profile and selector.
- A criterion fails if any of its current mapped checks fails. A criterion
  passes only if every mapped selector has a current pass and none fails.
  An omitted, errored or timed-out check cannot satisfy a selector.
- A requirement with a failed criterion is `FAILED`. One with all criteria
  verified is `VERIFIED`. A mix of verified and pending is
  `PARTIALLY_VERIFIED`. Missing evidence and requirements without
  implementation metadata use `NEEDS_REVIEW` when no criteria are verified.
- If the Git context cannot be established, show the reason in the summary
  and treat stored outcomes as history. Read status from a single SQLite
  snapshot without writing database state or launching tests.
