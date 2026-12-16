## Context

The self-verification artifact contains a revision map, reports and six badge pairs.

## Goals / Non-Goals

Publish complete results including failed checks. Keep incomplete artifacts out of the README.

## Decisions

Check the source SHA and report revision before staging files. Use one fast-forward commit with a CI skip marker. Restrict credentials to the publication step and check the authenticated user. Reject stale updates.

## Risks / Trade-offs

The main branch must accept the named user's pushes. Missing credentials block publication and are reported by CI.
