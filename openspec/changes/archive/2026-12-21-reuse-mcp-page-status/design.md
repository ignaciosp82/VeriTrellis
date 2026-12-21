## Context

`list_requirements` called `project.ReadOnlyStatus` and then `pageRequirements`. Status reads every requirement and its evidence, parses the specifications and mappings, resolves profiles, builds a verification plan per stored record and checks the Git worktree twice. Paging only needs the result once per project state.

## Decisions

- **Token before evaluation.** `project.ReadOnlyStatusToken` fingerprints the inputs of status without evaluating it. The server takes the token before it evaluates, so anything that changes during or after the evaluation also changes the next token: a snapshot can be older than reality only in ways that make the next token differ, never the reverse.
- **What the token covers.** The clean revision from the same check status uses (`cleanRevision`), which also covers tracked and untracked specification files; the bytes of `veritrellis.toml` and every mapping file; every requirement and criterion row (they change in place on reimport and retirement); count and highest ID of automated and manual evidence, which are append-only; import membership size; each configured profile's resolved command and executable hash; the verification environment. A dirty worktree gives no token, because status then reports no current evidence and pages are evaluated each time.
- **Snapshots only for paging.** Only `list_requirements` continuation pages reuse a snapshot. Other tools evaluate status per call as before. A cursor names its snapshot with a random ID in the optional `k` field; old cursors without it are accepted and evaluated.
- **Bounded memory.** At most 4 snapshots, each dropped after 15 minutes; the oldest is evicted first. A missing snapshot only costs an evaluation.
- **Same checks.** A reused snapshot goes through the same revision, filter and earlier-pages checks, so results are neither lost nor duplicated.

## Limits

- Specification files ignored by Git are outside the clean-revision check. Editing one between two pages of the same listing, without any other change, can leave that listing on the snapshot for up to 15 minutes. Verification already treats such files as outside the committed revision.
- The token still runs the Git checks of status (about 110 ms of the 150 ms per page in the measurement below). Bounding those is outside this issue.

## Measurements

Linux container, 4 vCPU. 1,000 requirements, 5,000 criteria, 5,000 current automated results from `vt verify --all`, `limit` 50.

| Listing | Before | After |
| --- | --- | --- |
| All requirements, 20 pages | 9.0 s, 20 evaluations | 3.4 s, 1 evaluation |
| `state: FAILED`, 20 pages | 9.2 s, 20 evaluations | 3.3 s, 1 evaluation |
| First page | about 460 ms | about 620 ms (token plus evaluation) |
| Each later page | about 450 ms | about 150 ms (token) |
