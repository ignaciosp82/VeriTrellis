## Context

The #219 regression involved heading recognition in Markdown. Successful validation alone does not guarantee both parsers found the same scenarios.

## Goals / Non-Goals

Exercise the real upstream CLI and persisted vt output. Leave production parsing and the offline fixtures unchanged.

## Decisions

Use a disposable project and compare exact ordered lists of requirement IDs and their scenario IDs. Lists retain duplicates and detect reassignment. Reuse the Linux CI build and install the pinned tool outside the checkout.

## Risks / Trade-offs

The npm registry can fail independently of the importer. Log both expected and observed CLI versions and document local reproduction and upgrade review.
