# Design

## Context

Go grouping (#137, #138) builds one filtered command and settles each case from its events. Pytest checks use an adapter that runs exactly one node. JUnit XML checks run a fixed command and read one case from its reports.

## Goals / Non-Goals

Extend grouping to both runners with the same approval, revalidation and recording. Keep the isolated paths as they are. Reducing the JUnit command to the approved cases stays with the project, since each tool filters differently.

## Decisions

- **One option for each boundary.** `group_by_package`, `group_by_file` and `group_by_command` say what shares a process. Each is valid for one runner only and defaults to off.
- **Pytest groups by file.** Files with the same base name or conflicting `conftest.py` settings cannot break each other. A separate adapter collects the file and keeps the exact nodes, so a missing node does not stop the rest, as it would if pytest received its ID. The isolated adapter does not change, so existing plans keep their digest.
- **Limits.** 64 nodes and 16 KiB of node IDs, below the command line limit of Windows. JUnit commands do not grow, so 256 cases bound only the preview.
- **Explained exits.** As with Go, a pass counts beside a nonzero exit only if a failed case explains it. For JUnit XML that case may be one that no check selected, because the fixed command can run more tests. It explains the exit and gets no evidence.
- **Contradictions.** A failed case with exit 0, or the opposite, decides nothing. Pytest statuses other than 0 and 1 mean that the run itself broke.
- **Shared fixtures.** Pytest reports the cleanup error of a module fixture on the last test that uses it. The adapter cannot tell which other tests depend on it, so any cleanup error leaves no node `PASSED`.
- **Fallback.** Checks that cannot be grouped keep their own process. A run never starts extra processes after approval. `--isolated` gives the operator a separate plan to confirm doubtful results.

## Risks / Trade-offs

For the same JUnit command, an isolated check reports `ERROR` for a passing case beside a failed one, while a group reports `PASSED`. The isolated rule belongs to EXE-008 and stays as published.
