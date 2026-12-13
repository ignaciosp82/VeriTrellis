## Decisions

- Reuse the read-only evidence store and existing requirement IDs. History is available for previously recorded evidence and needs no schema migration, Git checkout, runner, or current test mapping.
- Each entry represents one stored check attempt or manual review. A batch produces separate entries for its checks. The current compliance state remains available through `vt status`.
- Sort entries by stored timestamp, then by kind and evidence ID for deterministic ties. Compare automated outcomes within a criterion, profile and test selector, and compare manual outcomes within a criterion. Include attempts on the same revision and preserve recorded outcomes such as timeouts and skips.
