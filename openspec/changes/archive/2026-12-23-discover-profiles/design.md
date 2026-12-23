# Design

## Context

Reusable groups with a literal prefix (#136) run any mapped test in their scope. The test inventory behind `vt suggest` already reads Go and pytest tests without running them.

## Goals / Non-Goals

Propose groups for Go and Python from files that Git tracks or does not ignore. Leave test tools that need a project-specific JUnit XML command to the person. Do not choose the execution mode, link tests or group Go processes.

## Decisions

- Build candidates from uncovered tests only. A test is covered by an explicit profile or by an existing scope, even a scope that rejects it. This makes a repeated run propose nothing.
- Use the widest prefix that matches no test of another runner, module or Python project and overlaps no configured scope. Split it into directories, packages or files otherwise.
- Support the Go module at the project root and the modules of a root `go.work`, because vt runs commands from the root. Report the rest.
- Treat a missing pytest reference, several Python projects and mapped tests that the group would reject as ambiguous. The last case would turn an excluded test into a blocked batch.
- Append text and compare the parsed configuration before and after, as mapping edits do. Refuse layouts where appending changes anything else.
- Keep `--approve <digest>` as in other commands. The digest covers the file before and after the change.

## Risks / Trade-offs

Default pytest names miss customized collection, which a note explains. The proposed timeout is a fixed 120 seconds, because measuring one would run the tests. An interpreter that lacks pytest is only detected when a check runs.
