## Context

The graph introduced by #146 stores observations separately from a run. Re-executing a plan and redelivering the original run require different treatment.

## Decisions

Use a random 128-bit identifier created at invocation start, independent of clock, ordinal and Git revision. Carry the project with the ID across the admission boundary. A run references an immutable scope which resolves its original revision. Compare ordered selections and timestamps as instants. Copy selection slices on construction and admission. Only terminal records enter the graph. Completion means the invocation finished, including a finished attempt with failed cases.

## Risks

The caller supplies the one-based attempt number. Scope and mapping IDs must be immutable. The single-owner graph cannot authorize writes or coordinate concurrent publishers. Process facts and their own immutable keys belong to #148. Atomic durable replay belongs to the provider.
