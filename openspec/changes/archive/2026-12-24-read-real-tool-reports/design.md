# Design

## Context

vt reads JUnit XML from any tool, and no standard defines how to mark a test that did not run.

## Goals / Non-Goals

Never credit a test that did not run. Detecting passes that needed a retry is out of scope when the report does not show them.

## Decisions

- **A closed list of attribute values.** Only `status` and `result` with known words skip a case, so other uses of these attributes keep working.
- **Doubt gives an error.** jest-junit leaves a todo out of the count and writes `time="0"`. Nothing else tells it from a test that took less than a millisecond, so neither gets credit.
- **Aliases, not scores.** The label comes from an advisory in the same report. vt still derives no level from CVSS.

## Risks / Trade-offs

Fast Jest tests lose credit while their file has a todo. The alternative is to verify a criterion that has no test.
