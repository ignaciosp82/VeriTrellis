## Context

`project.ReadVerificationTrend` already reads Git ancestry and stored evidence without running checks, and the CLI encodes its result as JSON. The MCP server registers every query through `addQuery`, which declares read-only, idempotent, non-destructive and closed-world hints.

## Decisions

- **Reuse the CLI model.** The tool returns `project.VerificationTrend` unchanged, so the output matches `vt history --trend --format json` for the same project and limit, gaps included. Clients that know one shape know the other.
- **Bound by revision count.** `limit` is optional, defaults to 10 like the CLI and is capped at 100 instead of the CLI's 1000, because each revision lists every requirement in scope. Values outside 1 to 100 are rejected rather than clamped, as with `get_latest_evidence`.
- **No cursor yet.** The trend is already ordered (oldest first) and bounded by `limit`. A cursor would follow the conventions of the status pagination work (issue #42) once they exist; it is left out to avoid inventing a second convention.

## Risks

- With many requirements, 100 revisions can still produce a large response. The default of 10 keeps typical calls small, and agents can ask for fewer revisions.
