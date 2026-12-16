## Context

A criterion may have many observations and multiple kinds of support. Some sources define standalone requirements.

## Goals / Non-Goals

Preserve canonical identifiers and verdicts. Count each verified criterion once in the dashboard.

## Decisions

Expose the overlap in JSON. Subtract it from both inclusive counts to derive exclusive groups. Use verified criteria as the denominator. Preserve full source IDs for search and export. End the active OpenSpec requirement on sibling headings. Attach named table fields to Spec Kitty descriptions.

## Risks / Trade-offs

Rounding percentages can introduce a small discrepancy. Counts are exact. Importing richer source descriptions can require a fresh verification.
