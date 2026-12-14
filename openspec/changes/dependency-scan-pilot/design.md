## Decisions

- Select one scanner and lockfile format for the pilot. Use its structured output and documented process semantics, and approve execution through the existing vt profile flow.
- Apply an explicit severity threshold to a complete scan. Include dependency name, installed version, advisory identifier, and severity for each reported violation.
- Use deterministic fixtures for acceptance tests so advisory database changes do not change expected outcomes. Keep any live scanner check separate from those fixtures.
- Store valid policy decisions as `PASSED` or `FAILED`. Store incomplete execution as `ERROR` or `TIMEOUT` according to the failure. A nonzero process exit alone cannot establish a policy violation. Retain the report or diagnostic in CI.
