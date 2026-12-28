## Context

Existing evidence does not gain invented run IDs on migration.

## Goals / Non-Goals

Measure the real legacy and upgraded readers at three scales. Exercise native publication separately. Do not equate imported evidence with locally captured runs.

## Decisions

Use a schema 12 binary and the current binary on a single disposable file, compare deterministic outputs and time first and repeated reads. Use a smaller native workload to isolate capture costs and check the latest runs. Keep large datasets outside ordinary CI.

## Risks / Trade-offs

Filesystem cache eviction is advisory. Record resource limits and separate SQL load rates from production writer measurements. Fail on mismatches and never open a user database.
