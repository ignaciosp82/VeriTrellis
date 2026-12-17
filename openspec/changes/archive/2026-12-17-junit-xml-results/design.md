## Context

`exit-code` profiles credit every criterion their command covers. `pytest` and
`go-test-json` identify one case but are tied to one framework. JUnit XML has
no formal standard, so the adapter relies only on the elements that the common
producers share: `testsuites`/`testsuite` roots, `testcase` with `classname`
and `name`, and `failure`, `error` and `skipped` children. Reports captured from
pytest 9, Node 22, Vitest 5, Jest with jest-junit 17, gotestsum, Maven
Surefire, Gradle 8, PHPUnit 11 and .NET 8 (xUnit with JunitXml.TestLogger)
are kept as test fixtures, plus the documented Surefire rerun shape.

## Decisions

- **Report location.** vt creates an empty temporary directory for each local
  run and removes it afterwards. Arguments may contain `{report_dir}`, which is
  replaced only at execution time, so the approved plan and recorded command
  stay stable. The same path is exported as `VT_JUNIT_REPORT_DIR` for tools
  configured through environment or configuration files. Reports never land in
  the worktree, so the clean-revision check still applies, and a stale report
  can never be credited.
- **Docker.** The command runs with `{report_dir}` set to `/tmp/vt-junit` on the
  container's tmpfs. The bootstrap redirects the command's stdout to stderr and
  then writes the report directory to stdout as a tar stream, keeping the
  command's exit status. vt reads only top-level regular `.xml` entries.
- **Selector.** A case matches when `classname + "::" + name` equals the
  selector, after trimming surrounding whitespace in each attribute. Comparing
  the joined string avoids guessing where to split when either part contains
  `::`. Ambiguous matches are caught as duplicates.
- **Outcomes.**
  - Exactly one matching case across all report files is required; none or
    several gives `ERROR`.
  - `PASSED` requires no `failure`, `error` or `skipped` child and exit 0.
  - `FAILED` requires `failure` or `error` and a nonzero exit status. JUnit
    `error` is an unexpected exception in the test in Maven, Gradle and .NET;
    treating it as `ERROR` would hide regressions. The native `pytest` format
    keeps the distinction for pytest fixture errors.
  - `SKIPPED` requires `skipped` and exit 0.
  - Surefire `flakyFailure`/`flakyError` without a final failure gives `ERROR`:
    the case did not pass cleanly.
  - Any other combination, such as a passing case with a failing process, gives
    `ERROR`. Operators narrow the command to the selected case.
- **Safety limits.** At most 128 report files and 16 MiB in total. Strict XML
  parsing, UTF-8 only, no DTD, regular files only. Report content beyond the
  outcome is not stored.

## Risks

- Some tools write reports only to a configured location (Maven, Gradle, Jest
  with jest-junit). Their build or test configuration must read
  `VT_JUNIT_REPORT_DIR`; the documentation shows how, and the recipes were
  checked with real runs.
- jest-junit 17 writes cases excluded by `-t` without a `skipped` element, so
  they look like passes. The documentation selects Jest cases by file instead.
  Node, Vitest, pytest, gotestsum, Maven and Gradle omit or skip filtered cases.
- The Docker path is exercised with the real bootstrap under `/bin/sh` on the
  host; the CI Docker job still covers only the isolation boundary check.
