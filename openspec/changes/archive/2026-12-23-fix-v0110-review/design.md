# Design

## Context

The grouped event reader rejected any action it did not know. Go 1.25 added `attr`, and later releases can add more. The Go command was built without the profile timeout. The test inventory only looked at profiles that already existed, and scoped profiles exist only once a criterion maps the selector.

## Goals / Non-Goals

Fix the defects without changing approved commands or evidence identity for existing profiles. Credit for successful siblings of a failing test stays in #138.

## Decisions

- Ignore actions that decide no outcome. A case still needs its own `run` and one terminal event in a complete package stream that agrees with the exit status, so an ignored event can never produce a pass.
- Add `-timeout` only from 600 seconds, set one minute above the profile timeout. vt's timeout decides first, and a test binary that outlives a stopped `go` command still ends.
- Share one scope lookup between selector resolution, the test inventory and proposals.
- Keep trying the other Docker endpoints after a slow answer, and report the slow engine only when none is usable.

## Risks / Trade-offs

With an engine that hangs, `vt status` can wait up to 20 seconds per probe instead of 5.
