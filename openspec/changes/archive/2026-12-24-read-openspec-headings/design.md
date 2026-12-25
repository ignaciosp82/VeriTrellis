# Design

## Context

OpenSpec treats direct child headings of a requirement as scenarios, even across skipped levels. vt required an exact label and dropped the rest.

## Goals / Non-Goals

Import what OpenSpec counts. Track the depth of the active requirement and scenario. A deeper heading inside a scenario stays in its body. A sibling or shallower heading closes it.

## Decisions

- **Follow OpenSpec instead of warning.** A warning is easy to miss in CI, where the requirement would still pass.
- **Notes stay out.** A `###` heading without label or scenarios is not a requirement. OpenSpec rejects such a document in strict validation.

## Risks / Trade-offs

A `#### Notes` heading inside a requirement becomes a pending criterion. Use bold text for requirement notes or nest a heading inside a scenario.
