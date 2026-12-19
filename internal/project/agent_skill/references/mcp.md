# Read-only queries over MCP

When the `veritrellis` MCP server is connected, use its tools for reads instead of parsing CLI output. They never run tests or record evidence: verification, manual reviews, imports and bundles stay in the CLI.

| Tool | Inputs | CLI equivalent |
| --- | --- | --- |
| `get_project_status` | None | `vt status --format json` |
| `list_requirements` | Optional `state` filter | `vt status --format json` |
| `get_requirement_details` | Requirement `id` | `vt requirement --format json <id>` |
| `get_requirement_coverage` | Requirement `id` | `vt requirement --format json <id>` |
| `list_failed_verifications` | None | `vt status --format json` |
| `get_affected_requirements` | Project-relative `paths` | `vt verify --changed --dry-run --format json` |
| `get_latest_evidence` | Requirement `id`, optional `limit` | `vt history --format json <id>` |
| `get_verification_trend` | Optional `limit` (1 to 100, default 10) | `vt history --trend --format json` |

`get_project_status` and `list_requirements` return large responses in big projects. Prefer the per-requirement tools when you know the ID.

To connect the server, the person registers `vt mcp serve --project /absolute/path/to/project` in the agent's MCP settings. For example, in Claude Code:

```sh
claude mcp add veritrellis -- vt mcp serve --project "/absolute/path/to/project"
```
