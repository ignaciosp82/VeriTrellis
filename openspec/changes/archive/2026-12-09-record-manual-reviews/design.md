## Context

`vt status` evaluates current automated evidence from SQLite. Manual criteria
need explicit classification and a separate review record.

## Goals / Non-Goals

- Record who reviewed which criterion, what they observed, and the outcome.
- Keep reviews bound to a clean Git revision and the applicable criterion.
- The local CLI records the author supplied by the operator. Remote identity
  verification and access control are outside this change.

## Decisions

- Declare a criterion with `manual: true` in a configured mapping file. A
  criterion with automated test links cannot also be declared manual.
- Write reviews to a separate SQLite table, with a foreign key to the criterion
  and the commit, criterion and manual mapping fingerprint. A recorded review
  never substitutes for an automated test.
- Take the newest matching review when evaluating a manual criterion. Positive
  reviews verify it, negative reviews fail it, and missing current reviews
  leave it pending. Earlier results remain visible as history.
