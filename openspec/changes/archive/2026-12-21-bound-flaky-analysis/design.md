## Context

`readQualityGroups` joined every attempt with its requirement and criterion, ordered them, and appended each attempt to its group. Statuses were decided afterwards, so default output materialized attempts it then discarded.

## Decisions

- **Count in SQL, read attempts for listed groups.** One `GROUP BY` query returns per group the counts by result and `min(recorded_at || zero-padded id)`, which reproduces the old order of groups within a check (first attempt by time, then ID). Groups are sorted in Go by requirement source, line and ID, criterion line and ID, profile, selector and first attempt, exactly as the old ordered pass produced them. A second query per batch of 500 criteria reads attempts ordered by time and ID and keeps those of listed groups.
- **Groups keyed by criterion row.** The aggregate groups by criterion row ID, which maps one-to-one to the external requirement and criterion IDs used before.
- **`--all` keeps one pass.** When every group is listed, counting first would read evidence twice. `--all` therefore keeps the previous algorithm, which is also the reference in `TestTestQualityListedAttempts`.
- **MCP pages.** `get_flaky_checks` pages listed checks like `list_requirements`: `limit`, opaque `cursor`, `total`, `next_cursor`. The cursor fingerprints status, identity and attempt count of the checks before it, so new evidence that changes or reorders them invalidates it. Evidence lists are never cut: a check's evidence IDs are what makes a flag actionable.

## Measurements

`BenchmarkTestQuality`: 10,000 groups of 10 attempts (100,000 rows), Linux container with 4 vCPU. Before is the previous algorithm, which `--all` still uses.

| History | Before | Default listing now |
| --- | --- | --- |
| Consistent | 340 ms, 74 MB, 1.11 M allocations | 310 ms, 25 MB, 0.17 M allocations |
| Mixed (every tenth group flaky) | 340 ms, 74 MB, 1.11 M | 345 ms, 31 MB, 0.26 M |
| Error-heavy (every group lists errors) | 350 ms, 74 MB, 1.11 M | 600 ms, 83 MB, 1.03 M |

## Risks

- When nearly every group is listed without `--all`, evidence is read twice and the listing takes about 1.7 times as long. That needs execution errors in most checks; `--all` is unaffected.
