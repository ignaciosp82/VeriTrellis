## Context
Base and head imports share the evidence database.

## Goals / Non-Goals
Keep active coverage accurate and retain evidence. Do not infer identity across renames.

## Decisions
Use reversible retirement flags and record membership by row ID for clean Git revisions. Compare recorded base membership with active rows independently of check results.

## Risks / Trade-offs
Changing discovery scope can retire entries. Preview lists them and reimport restores their identities. An unrecorded base cannot establish removals.
