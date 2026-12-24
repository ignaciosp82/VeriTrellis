# Proposal

## Why

Renaming a specification file, or moving a requirement to another one, blocked every later import: the ID stayed bound to the old path, even after its retirement. The only way out was to delete the database and its evidence.

A criterion whose test ran under two profiles was also `VERIFIED` when one passed and the other timed out. `vt history --trend` already left it unverified.

## What Changes

- An ID that left its file and appears in another one is a `move`. The requirement keeps its criteria and evidence.
- A check is `VERIFIED` only if the latest current attempt of every profile that ran it passed.
- An import that finds nothing says where to look.

## Capabilities

### New Capabilities

### Modified Capabilities

- `requirements-import` recognizes moved requirements.
- `evidence` evaluates several profiles of one test.

## Impact

The database schema stays the same. A gate that passed with a timed out profile can become indeterminate until that check passes.
