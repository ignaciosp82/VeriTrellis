## Why

Case-level evidence currently needs a dedicated adapter per framework: pytest
and Go test JSON. Most other tools (Jest, Vitest, Node, gotestsum, Maven,
Gradle, .NET, PHPUnit and pytest itself) can already write JUnit XML, which
names each test case. One adapter for that format covers most languages, while
generic commands remain available for builds, linters and scripts.

## What Changes

- Add a `junit-xml` result format for verification profiles.
- Give every execution a new, empty report directory, passed to the command
  through a `{report_dir}` placeholder and the `VT_JUNIT_REPORT_DIR` variable.
- Select one test case by `classname::name` and normalize its outcome together
  with the process exit status.
- Return the report from Docker without writing to the project checkout.
- Document configuration for common tools and add a Node example.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `safe-execution`: verify an exact test case from JUnit XML reports.

## Impact

Profile validation, local and Docker execution, evidence classification,
documentation, examples, self-verification mappings and ROADMAP section 13.16.
Existing result formats and stored evidence are unchanged.
