## Context

`junitOutcome` reads `failure`, `error`, `skipped` and Surefire flaky elements
of the selected case and returns one of the five evidence results. JUnit XML
has no standard meaning for the two failure elements, but Maven Surefire,
Gradle, PHPUnit, .NET loggers and pytest all use `failure` for a failed
assertion and `error` for an unexpected exception or a broken fixture. Node,
Vitest, Jest and gotestsum write only `failure`.

## Decisions

- **Detail, not a new result.** The result stays `FAILED` for both elements,
  as accepted for the JUnit runner: treating `error` as `ERROR` would hide
  regressions in frameworks that report crashed tests as errors. The kind is
  extra detail on the evidence and never changes status, gates, diffs or
  badges.
- **Values.** `failure` when the case has a `failure` element, otherwise
  `error`. A case with both is a failed assertion first. The kind is empty for
  every other result and for other result formats.
- **Schema 8.** A new `failure_kind TEXT NOT NULL DEFAULT ''` column with a
  `CHECK` limiting it to `''`, `failure` and `error`. Schema 7 is not released
  yet, but databases at schema 7 already exist from development builds, so a
  separate step is safer than changing the schema 7 migration. Both steps run
  in one upgrade from v0.4.0. Readers of older databases select an empty kind.
- **Display.** Text and Markdown show `FAILED (error)`; JSON adds an optional
  `failure_kind` field next to `result`, omitted when empty, so existing
  consumers keep working.
- **Bundles.** `failure_kind` is an optional field of automated records in
  `veritrellis.evidence/v1`. Bundles without failed JUnit evidence are
  unchanged. Import validates the value and treats a different kind for the
  same evidence ID as a conflict.

## Risks

- Some tools may use `error` for other conditions (for example timeouts). The
  kind repeats what the report says and the documentation describes it that
  way, without further interpretation.
