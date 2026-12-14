## Decisions

- Run the pilot's offline exact-version scanner on a single direct npm lockfile v3 dependency. Compare synthetic catalog entries locally. Exit zero means the scanner produced JSON for validation. A nonzero exit indicates an execution error. Use approved pytest profiles and reject high and critical findings.
- Apply an explicit severity threshold to a complete scan. Include dependency name, installed version, advisory identifier, and severity for each reported violation.
- Use deterministic fixtures for acceptance tests so advisory database changes do not change expected outcomes. Keep any live scanner check separate from those fixtures.
- Store valid policy decisions as `PASSED` or `FAILED`. Store incomplete execution as `ERROR` or `TIMEOUT` according to the failure. A nonzero process exit alone cannot establish a policy violation. Retain the report or diagnostic in CI.
