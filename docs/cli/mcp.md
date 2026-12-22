# vt mcp serve

Serve read-only project queries over MCP stdio.

## Usage

```text
vt mcp serve [--project <path>]
```

## Arguments and options

| Argument | Meaning |
| --- | --- |
| `--project` | Path to an initialized project. Defaults to the working directory. Prefer an absolute path. |

## Prerequisites

Initialize the project and import requirements. Configure a [client](../architecture.md#local-mcp-server) to launch the server and exchange JSON-RPC messages over standard input and output.

## Examples

```sh
vt mcp serve --project /absolute/path/to/project
```

## Example output

The server waits for a client handshake. A tools/list response includes get_project_status.
`get_project_status` with `summary: true` returns counts and requirement states
without criteria. `list_requirements` is paginated: it returns up to `limit`
requirements (50 by default, at most 200), the `total` that match, and a
`next_cursor` to pass back for the next page. A cursor from another revision or
filter is rejected. The server evaluates the project once for the first page and
reuses that result for later pages while the commit, configuration, mappings,
imported requirements, recorded evidence and profile executables stay the same.
Any change makes the next page evaluate the project again.
With a [dependency graph](../configuration.md#dependency-graph), `get_affected_requirements`
also returns `inferred` criteria with their dependency path and `unknown_reasons`, read from the graph at HEAD.
`get_verification_trend` returns the same data as `vt history --trend --format json`
for an optional `limit` of 1 to 100 revisions (default 10). Each revision lists
every requirement in scope; `summary: true` leaves those lists out and keeps the
counts, gaps, scope changes, regressions and recoveries.
`get_flaky_checks` returns the same data as `vt history --flaky --format json`:
checks that both passed and failed on one revision and execution context, mixed
checks below `quality.minimum_attempts`, and checks with timeouts or execution
errors, each with its evidence IDs. Consistent checks are only counted.
Listed checks come in pages of up to `limit` (100 by default, at most 500)
with `total` and `next_cursor`, like `list_requirements`; each check keeps
all its evidence IDs.
With [`mcp.allow_verification_requests`](../configuration.md#agent-requests) the
server adds two tools. `request_verification` records a request to run the mapped
checks of a `requirement`, optionally one `criterion` or `profile`, with a
`reason`. It returns the request ID and runs nothing. `get_request` returns its
state and, once a person approved and ran it with [vt requests](requests.md), the
result and evidence ID of each check. A default session does not list these tools.
If the project is missing or not initialized, the server still starts, writes
the reason to standard error, and returns it as an error from each tool call.

## Exit codes

0 on success and 1 on error.

## Common errors

If the client cannot connect, check the executable path. If tool calls report
that no project is available, check the `--project` path. Use the CLI for imports and to approve verification runs. If the request tools are missing, enable them and restart the server.

## Related commands

[vt integrate](integrate.md) · [vt requests](requests.md) · [Command index](README.md) · [Troubleshooting](../troubleshooting.md)
