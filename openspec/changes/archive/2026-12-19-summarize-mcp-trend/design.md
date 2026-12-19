## Context

`get_verification_trend` returns `project.VerificationTrend` unchanged. `get_project_status` and `list_requirements` already accept `summary`, implemented as a view type in `internal/localmcp` that leaves out the detail lists.

## Decisions

- **Same convention as status.** `summary` is optional and false by default, so existing clients and the CLI comparison keep working. The tool description points agents to it.
- **View type, not a model change.** `trendResult` mirrors the trend header and embeds each `project.TrendRevision`, shadowing `requirements` with a pointer. Full mode keeps the key for every revision, as the CLI writes it; summary mode omits it. `project.VerificationTrend`, the CLI and the HTML report are untouched.
- **Keep the transition lists.** Regressions, recoveries, added and removed requirements stay in summary mode, because they are what an agent reads a trend for and they are small.

## Risks

- Evidence IDs are only in full mode. Agents that need them ask for fewer revisions or call `get_latest_evidence` for one requirement.
