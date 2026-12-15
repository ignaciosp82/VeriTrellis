## Context

Separate Docker jobs cannot provide current evidence in the main database.

## Goals / Non-Goals

Replay approved checks with the built binary. Keep external gaps explicit.

## Decisions

Use temporary Git projects for CLI transitions and a pinned container for offline checks. Run isolation in a separate nested plan limited to one selector to avoid recursion.

## Risks / Trade-offs

Docker availability and image pulls affect CI. Fail closed when unavailable.
