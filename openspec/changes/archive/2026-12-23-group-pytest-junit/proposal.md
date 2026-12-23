# Proposal

## Why

[Issue #139](https://github.com/ignaciosp82/VeriTrellis/issues/139). Grouped batches only covered Go. Projects tested with pytest, or with tools that write JUnit XML, still started one process for each check.

## What Changes

- `group_by_file = true` lets a reusable pytest profile run the selected nodes of a file in one process.
- `group_by_command = true` lets a reusable JUnit XML profile read all its cases from one run of its command.
- Each check keeps its own outcome, failure kind and evidence, locally and in Docker.
- Previews name the shared cases as `Group:` and `group`. They were `Go group:` and `go_group`, which no release has published.

## Capabilities

### New Capabilities

### Modified Capabilities

- `safe-execution` defines grouping and attribution for pytest and JUnit XML.

## Impact

Reusable profiles, batch planning and previews, the pytest adapter, JUnit XML results and the Docker self-verification. Isolated checks, custom profiles, approvals of ungrouped checks and the database schema stay the same.
