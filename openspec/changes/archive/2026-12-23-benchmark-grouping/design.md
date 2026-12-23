# Design

## Context

Grouping arrived in #137, #138 and #139 with tests of their own. Nothing compared a whole project in both layouts or measured the gain, and #143 already relies on groups for self-verification.

## Goals / Non-Goals

Prove equal outcomes and approval boundaries on the three platforms, and publish costs that others can reproduce. CI does not enforce times, because shared runners vary too much. Docker timings are out of scope. Its grouped results are covered by EXE-013-05.

## Decisions

- Generate the fixture instead of committing it. Its size is a parameter, so CI runs a small one and the measurements a large one.
- Keep profile names, arguments and timeouts the same in both layouts. The evidence stays comparable, and the comparison itself becomes part of the check.
- Measure the approved run and leave out the preview, which starts no process.
- Give every cold run an empty `GOCACHE`. The warm runs share one filled beforehand.
- Sample memory of the process tree from `/proc`, so only Linux reports it.
- Compare this repository with the mappings of the older revision. Tests added later have no standalone profile.

## Planning cost

The first measurements showed a changed run of two processes taking 11 seconds. A profile showed that `vt` hashed the Go executable once per profile, more than six seconds for 401 checks, and again for the members of a group before its launch. The profiles of one loaded configuration now share that digest and the Docker engine query of each image. Every launch still loads the configuration and prepares its plans again, so EXE-004 keeps detecting an executable that changed after approval. Digests are not kept between plans, because size and modification time do not prove that a file is unchanged.

## Risks / Trade-offs

The equivalence run adds about half a minute to each CI platform. The published times will age, so the page gives their date, environment and commands.
