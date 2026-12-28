## Context

Queries read authoritative evidence directly. Full snapshot queries require process assignments, timeouts and independent project identity too.

## Goals / Non-Goals

Reduce redundant rows and statement count. No loss of attempts or manual provenance, unsafe SQLite settings or automatic retries.

## Decisions

Use compact storage for a complete large group. Store one immutable template with scope, selection, definitions and contexts. Store the variable observations separately with a checksum. Map original evidence IDs to process and result IDs using integer references. Retain the general graph writer for incremental runs and independent provider publications.

## Risks / Trade-offs

Validate every reconstructed snapshot and fail closed on missing identities, corrupt payloads or short writes. Benchmark full writes and reads separately.

For multiple groups with at least eight active criteria, share an immutable catalog, retain per-group observations and recheck the manifest at each extension. If a single template exceeds the record limit, use the graph encoding. Reset SQLite query_only on explicit write transactions after a pooled read. A file opened read-only remains read-only.

Use one transaction-local decoded template for a sequence of reads. Recheck its digest every time and clone all maps and slices before handing out a snapshot. Older cached data must never mask corruption or caller mutation. A group of 256 or more checks requests 16 MiB of SQLite page cache. This is a working set target and does not change synchronization or journal mode.
