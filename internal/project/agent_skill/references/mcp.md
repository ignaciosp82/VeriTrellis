# Queries and requests over MCP

When the `veritrellis` MCP server is connected, use its tools for reads instead of parsing CLI output. They never run tests or record evidence: verification, manual reviews, imports and bundles stay in the CLI.

| Tool | Inputs | CLI equivalent |
| --- | --- | --- |
| `get_project_status` | Optional `summary` | `vt status --format json` |
| `list_requirements` | Optional `state`, `limit`, `cursor`, `summary` | `vt status --format json` |
| `get_requirement_details` | Requirement `id` | `vt requirement --format json <id>` |
| `get_requirement_coverage` | Requirement `id` | `vt requirement --format json <id>` |
| `list_failed_verifications` | None | `vt status --format json` |
| `get_affected_requirements` | Project-relative `paths` | `vt verify --changed --dry-run --format json` |
| `get_latest_evidence` | Requirement `id`, optional `limit` | `vt history --format json <id>` |
| `get_verification_trend` | Optional `limit` (1 to 100, default 10), `summary` | `vt history --trend --format json` |
| `get_flaky_checks` | Optional `limit` (1 to 500, default 100), `cursor` | `vt history --flaky --format json` |

`get_project_status` returns the full status, which is large in big projects. Pass `summary: true` for counts and requirement states only. `list_requirements` returns pages of 50 by default; pass its `next_cursor` back, with the same `state`, until it is absent. `get_verification_trend` lists every requirement at every revision; pass `summary: true` unless you need evidence IDs. Prefer the per-requirement tools when you know the ID.

## Requests and proposals

The project can allow each of these tools under `[mcp]`. If one is missing, it is not allowed: use the CLI workflow with the person.

| Tool | Inputs | Purpose |
| --- | --- | --- |
| `preview_verification` | `requirement`, optional `criterion`, `profile`, `isolated` | See what a request would select, without recording it |
| `request_verification` | `requirement`, `reason`, optional `criterion`, `profile`, `isolated` | Ask a person to run the mapped checks at the current commit |
| `propose_mapping` | `requirement`, `criterion`, `tests`, `reason` | Propose linking existing tests to a criterion |
| `propose_manual_evidence` | `requirement`, `criterion`, `result`, `description`, `reason` | Draft a manual review for the person to confirm |
| `get_request` | Request `id` | Read the decision and outcome while that request permission remains enabled |

1. Commit the work. A request for another commit is stale.
2. Before a verification request, call `preview_verification` with the same selection. Resolve every `blocked` entry. If a selector is ambiguous, `candidates` lists the groups that match: pass one as `profile` when the project makes the choice clear, or ask the person. Tell the person which criteria are `excluded`.
3. Call the tool with a short, factual reason, and give the person the ID: they review it with `vt requests --id <id>` and approve it there. Do not approve your own request.
4. Later, call `get_request`. A `COMPLETED` verification means the checks ran: read the `result` of each check, also when several shared a launch. A completed mapping is an uncommitted change in the worktree, not evidence. Treat `PENDING`, `REJECTED`, `STALE` and `INTERRUPTED` as missing evidence. Do not poll in a loop or repeat a rejected request.

`profile` accepts a profile name or a reusable group. Checks with the same `group` run in one process. Pass `isolated: true` to ask for separate launches, for example after a grouped `ERROR`. An approval covers only the reviewed selection, grouping and commit. To add or change checks, make a new request.

Read the test before proposing a mapping, and say in the reason which assertion covers the criterion. In a manual review, describe only what was really observed, and say if you observed it or the person told you.

`vt requests --all --format json` lists every request.

## Connect the server

To connect the server, the person registers `vt mcp serve --project /absolute/path/to/project` in the agent's MCP settings. For example, in Claude Code:

```sh
claude mcp add veritrellis -- vt mcp serve --project "/absolute/path/to/project"
```
