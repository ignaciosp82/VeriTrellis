## Why

A passing test says little if it would also pass with broken code. Mutation testing tools measure that, but vt could only record their exit code: no score, no counts and no way to tell a weak suite from an interrupted run. Issue #49 (DESIGN 13.1, milestone v0.10.0) asks to import one external mutation report.

## What Changes

- New result format `mutation-json`, which reads the mutation testing report schema (versions 1 and 2) that StrykerJS, Stryker.NET and Stryker4s write.
- New setting `mutation.minimum_score` (1 to 100, no default). A `mutation-json` profile is blocked without it.
- Evidence keeps the tool and version, the score, one count per mutant status and up to 100 mutants that were not killed, with location and covering tests. Text, JSON, Markdown, HTML, MCP and evidence bundles show it.
- A StrykerJS example with reports recorded from real runs.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- mutation-testing: judge external mutation reports (MUT-002).

## Impact

`internal/project` (runner, storage schema 11, bundles, reports), `cmd/vt` output, documentation, agent skill, site and `examples/mutation-report`. Bundles with mutation evidence cannot be imported by older releases, which reject unknown fields.
