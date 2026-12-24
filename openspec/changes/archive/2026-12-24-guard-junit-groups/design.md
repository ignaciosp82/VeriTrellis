# Design

## Context

The command of a JUnit XML profile is fixed, so its reports can hold cases that no check selected. The [grouping design](../2026-12-23-group-pytest-junit/design.md) let those cases explain the exit.

## Goals / Non-Goals

Never record a pass that an error of the whole run may contradict. Recognizing the wording of each tool is out of scope.

## Decisions

- **Selected failures only.** Vitest reports unhandled errors under a class of its own, and a failed suite hook under the class of the tests. No attribute separates them from a test in every tool, but no check selects them either.
- **Failed and skipped cases keep their result.** The error of the run does not make them pass.

## Risks / Trade-offs

A failing test without a mapping turns the passing cases of its command into `ERROR`. The same happens to a group of more than 256 cases when the failure is in another part. An isolated check already behaves like this. A tool that leaves a failed hook out of its report still hides it behind another failed case.
