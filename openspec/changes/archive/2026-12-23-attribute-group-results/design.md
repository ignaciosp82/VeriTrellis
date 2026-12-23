# Design

## Context

Grouping (#137) shipped with a conservative rule: a nonzero exit made every pass an `ERROR`, and any missing case discarded the whole stream. `go test -json` reports a start and one result for each test, so the stream itself can tell the cases apart.

## Goals / Non-Goals

Attribute each selected top-level case from one read of the stream. Subtests stay outside groups, isolated checks keep their reader, and pytest and JUnit groups belong to #139.

## Decisions

- **Broken stream or case error.** Truncated output, malformed lines, an unfinished package, repeated or out of order events, and results that contradict the process exit say that the stream cannot be trusted, so no case gets credit. A case without a run or a result, for example after a panic in an earlier test, says nothing about the others and is an error of its own.
- **Explained failures.** With a nonzero exit, a pass counts only if a selected case failed. The filter is exact, so nothing else can explain the exit except the package itself: compilation, `TestMain`, an early `os.Exit` or the time limit of `go test`. Those leave no pass.
- **Subtests.** They never decide a case. A parent that passes over a failed subtest contradicts how `go test` works and breaks the stream.
- **Timeouts and interruption.** A run stopped by vt records `TIMEOUT` for every mapping, including cases that had finished. A cancelled run records nothing.
- **Output limit.** Allow 4 MiB for each case, the limit of an isolated check, up to 64 MiB for the process.
- **Evidence.** Each record keeps the exit code and duration of the shared process, so a `PASSED` record can carry exit code 1.

## Risks / Trade-offs

When a case fails, a package failure that happens as well, such as a `TestMain` cleanup error, cannot be told apart from it. `--isolated` settles such doubts.
