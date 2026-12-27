## Context

Issue #158 precedes the provider contract in #152. The existing bundle importer has narrower guarantees than a shared release history.

## Goals / Non-Goals

Define the guarantees each policy can rely on, with observable failure outcomes. Do not select a remote backend or change the current importer.

## Decisions

Maintain one matrix in docs/history-threat-model.md linked from DESIGN.md. Record the baseline control and test once, then add stronger controls and distinct counterexamples for Team and Enterprise. Treat storage rights, signing authority and independent freshness as separate decisions.

## Risks / Trade-offs

A provider may lack a required guarantee. Refuse the affected operation and report the gap. Defer runnable provider fixtures and normative scenarios to the corresponding behavior changes.
