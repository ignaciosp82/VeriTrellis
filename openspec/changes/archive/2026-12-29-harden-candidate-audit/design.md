## Context

The compatibility table and compact snapshot carry redundant evidence attribution. Draft releases may contain assets left over from a failed upload.

## Goals / Non-Goals

Check the redundant fields and exact file set. Preserve valid reads and retries. Do not delete unexpected assets.

## Decisions

Compare stable IDs and original context, not mutable titles. Verify the complete local inventory and remote draft before publishing.

## Risks / Trade-offs

Fail closed on mismatches. Require manual inspection of unexpected draft assets.
