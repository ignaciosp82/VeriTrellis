## Decisions

- Use `result_format = "pytest"` and configure the Python interpreter as
  the profile command. Pass the configured node ID to pytest as one argument.
- Embed a small adapter using pytest's report hooks to collect setup, call
  and teardown outcomes for the exact node. Bind the adapter to the approved plan.
- Record only bounded structured events in an ephemeral report. Keep tests,
  profiles, revisions and evidence under the existing verification policy.
- Require exactly one collected matching node and all passing phases for
  `PASSED`. Normalize fixture errors, missing nodes and invalid reports to
  `ERROR`, and skips and expected failures to `SKIPPED`.
