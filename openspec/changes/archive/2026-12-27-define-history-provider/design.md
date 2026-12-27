## Context

The domain owns eligibility and scope. Providers own atomic writes and consistent snapshots. Sharing mutable slices across a boundary can bypass replay checks.

## Decisions

Use explicit field order, length-prefixed UTF-8 and raw artifact bytes. Compare membership as a set without modifying restored data. Require explicit provider capabilities and separate read-only and synchronization interfaces. Exercise a reusable contract with a disposable in-memory provider.

## Risks

A capability declaration needs backend conformance tests. Serialization for tests is not a storage format. Durable transactions, migration and distributed guarantees require separate changes. See docs/architecture.md for rollback and rejected alternatives.
