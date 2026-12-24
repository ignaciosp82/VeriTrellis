# Design

## Context

OpenSpec treats every `####` heading inside a requirement as a scenario. vt required an exact label and dropped the rest.

## Goals / Non-Goals

Import what OpenSpec counts. Guessing scenarios from other heading levels or bold text is out of scope, because OpenSpec does not count them either.

## Decisions

- **Follow OpenSpec instead of warning.** A warning is easy to miss in CI, where the requirement would still pass.
- **Notes stay out.** A `###` heading without label or scenarios is not a requirement. OpenSpec rejects such a document in strict validation.

## Risks / Trade-offs

A `#### Notes` heading inside a requirement becomes a pending criterion. Use bold text or a deeper heading for notes.
