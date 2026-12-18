## 1. Record

- [x] 1.1 Return the failing element from the JUnit parser and store it with the evidence.
- [x] 1.2 Add schema version 8 with the `failure_kind` column; read older databases without it.
- [x] 1.3 Carry the kind in evidence bundles and validate it on import.

## 2. Show

- [x] 2.1 Show the kind in `vt verify`, `vt status`, `vt history` and Markdown and HTML reports, and as `failure_kind` in JSON output.

## 3. Verify

- [x] 3.1 Test the kind on reports captured from pytest, Maven Surefire and PHPUnit, which write both elements.
- [x] 3.2 Test the upgrade of schema 7 evidence and rejection of unknown kinds.
- [x] 3.3 Test the CLI output formats and an export and import round trip.
- [x] 3.4 Map EXE-008-05 in self-verification.

## 4. Document

- [x] 4.1 Update docs/configuration.md, docs/data-model.md and DESIGN 13.16.
- [x] 4.2 Merge the delta into `openspec/specs/safe-execution` and archive the change.
