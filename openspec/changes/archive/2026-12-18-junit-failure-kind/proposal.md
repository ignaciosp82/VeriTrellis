## Why

A failed `junit-xml` case is stored as `FAILED` whether the report used a
`<failure>` element (an assertion did not hold) or an `<error>` element (the
test crashed with an unexpected exception). The parser already sees both, but
the distinction is dropped, so reviewers cannot tell a broken expectation from
a broken test setup without rerunning the test ([#39](https://github.com/ignaciosp82/VeriTrellis/issues/39)).

## What Changes

- Record which JUnit element failed the case as a failure kind (`failure` or
  `error`) on the evidence. The outcome stays `FAILED`.
- Database schema version 8 adds the `failure_kind` column. Evidence recorded
  before it keeps an empty kind and reads as before.
- Show the kind as `FAILED (error)` in `vt verify`, `vt status`, `vt history`,
  `vt requirement` and Markdown and HTML reports, and as `failure_kind` in JSON
  output and in the MCP status and failure list.
- Evidence bundles carry the kind, and import rejects a kind on a result other
  than `FAILED`.

## Capabilities

### Modified Capabilities

- `safe-execution`: record the JUnit element behind a failed case.

## Impact

`internal/project` (JUnit parser, verification, schema, history, status,
report, evidence bundles), `cmd/vt` (text, Markdown and HTML output), docs
(configuration, data model, DESIGN 13.16) and self-verification mappings.
Schema 8 ships in v0.5.0 together with schema 7, so users of v0.4.0 (schema 6)
upgrade once.
