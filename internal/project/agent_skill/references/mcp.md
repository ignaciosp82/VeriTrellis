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
| `get_flaky_checks` | None | `vt history --flaky --format json` |

`get_project_status` returns the full status, which is large in big projects. Pass `summary: true` for counts and requirement states only. `list_requirements` returns pages of 50 by default; pass its `next_cursor` back, with the same `state`, until it is absent. `get_verification_trend` lists every requirement at every revision; pass `summary: true` unless you need evidence IDs. Prefer the per-requirement tools when you know the ID.

## Request a verification run

If the project sets `mcp.allow_verification_requests = true`, two more tools appear:

| Tool | Inputs | Purpose |
| --- | --- | --- |
| `request_verification` | `requirement`, `reason`, optional `criterion`, `profile` | Ask a person to run the mapped checks at the current commit |
| `get_request` | Request `id` | Read the decision and the results |

1. Commit the work. A request for another commit is stale.
2. Call `request_verification` with a short, factual reason, and give the person the ID: they review it with `vt requests --id <id>` and approve it there. Do not approve your own request.
3. Later, call `get_request`. `COMPLETED` means the checks ran: read each `result`. Treat `PENDING`, `REJECTED`, `STALE` and `INTERRUPTED` as missing evidence. Do not poll in a loop or repeat a rejected request.

`vt requests --all --format json` lists every request.

## Connect the server

To connect the server, the person registers `vt mcp serve --project /absolute/path/to/project` in the agent's MCP settings. For example, in Claude Code:

```sh
claude mcp add veritrellis -- vt mcp serve --project "/absolute/path/to/project"
```
