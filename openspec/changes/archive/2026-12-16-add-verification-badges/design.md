## Context

The report already selects current evidence. Quality gates handle missing comparisons and exceptions.

## Goals / Non-Goals

Reuse one report for all indicators. Keep evidence details out of shareable badge files.

## Decisions

Use verified requirements and criteria over their respective totals. Compute direct support over all criteria. Evaluate the optional policy against the same report. Incomplete comparisons display unavailable unless a regression is confirmed. Stage the complete set before publishing to a fresh directory.

## Risks / Trade-offs

Publication paths are deployment-specific. The caller supplies the report link. A fresh destination avoids overwriting unrelated files.
