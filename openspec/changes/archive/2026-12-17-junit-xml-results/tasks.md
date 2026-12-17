## 1. Runner

- [x] 1.1 Add the `junit-xml` result format with profile validation and the `{report_dir}` placeholder.
- [x] 1.2 Create a fresh report directory per local run and return reports from Docker as a tar stream.
- [x] 1.3 Parse reports with size, file and DTD limits, and normalize the selected case with the exit status.

## 2. Verify

- [x] 2.1 Test outcomes on reports captured from pytest, Node, Vitest, Jest, gotestsum, Maven, Gradle, PHPUnit and .NET, plus the Surefire rerun shape.
- [x] 2.2 Test rejection of missing, duplicated, malformed, oversized and linked reports.
- [x] 2.3 Verify the Node example and a pytest run through vt, and the Docker bootstrap under /bin/sh.
- [x] 2.4 Map EXE-008 in self-verification.

## 3. Document

- [x] 3.1 Document configuration for common tools, the example, README, architecture, landing page and ROADMAP 13.16.
- [x] 3.2 Merge the delta into `openspec/specs/safe-execution` and archive the change.
