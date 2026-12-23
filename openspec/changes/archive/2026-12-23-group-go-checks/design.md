# Design

## Context

Existing shared runs deduplicate identical commands and copy one outcome. Distinct test selectors require a different filter and independent case outcomes.

## Goals / Non-Goals

Reduce launches for explicit opt-in Go batches after impact selection. Preserve isolated plans, evidence keys and the existing shared-check behavior. Defer subtest grouping, credit for successful siblings after a failing exit and general migration to later issues.

## Decisions

- Use `group_by_package = true` only on reusable Go profiles. Apply grouping after full or changed selection, including explicit-only filtering. Allow `--isolated` to skip this step.
- Normalize only the generated exact test filter. Partition by package, command, executable, environment, revision, root, platform, timeout and complete Docker settings. Sort and escape top-level names, chunk at 64 distinct cases and 4096 filter bytes. Keep ungroupable plans separate.
- Include concrete groups in batch approval. Recreate each individual plan and rebuild the exact group before execution. Store actual argv and preserve individual evidence identities.
- Validate a bounded Go event stream for the selected package and cases before credit. Record errors on incomplete or contradictory results. Retain the existing transaction per launch.

## Risks / Trade-offs

Tests can share process state or exhaust a shared timeout. Grouping defaults off. Explicitly document conservative outcomes on package failure pending #138.
