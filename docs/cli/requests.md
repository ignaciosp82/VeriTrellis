# vt requests

Review, approve and audit the verification runs that agents request through MCP.

## Usage

```text
vt requests [--all] [--format text|json]
vt requests --id <id> [--approve <digest> | --reject] [--format text|json]
```

## Arguments and options

| Argument | Meaning |
| --- | --- |
| `--all` | List every recorded request, including decided and stale ones. By default only pending requests appear. |
| `--id` | Show one request. A pending request also shows the exact checks that would run and their approval digest. |
| `--approve` | Run the request with the digest from its review. |
| `--reject` | Decline the request. |
| `--format` | `text` (default) or `json`. |

## Prerequisites

Let agents record requests with a [setting](../configuration.md#agent-requests) in `veritrellis.toml` and connect [the MCP server](mcp.md). Reviewing a request needs the same clean Git revision as `vt verify`.

## Examples

```sh
vt requests
vt requests --id 9f2c41d07ab3
vt requests --id 9f2c41d07ab3 --approve <digest>
```

## Example output

```text
Request: 9f2c41d07ab3
Kind: verification
State: PENDING
Commit: 4c1d...
Selection: REQ-042 / SC-042-01
Requested: 2026-12-22T10:15:00.000Z by "claude-code" (name reported by the client)
Reason: "Token expiry fixed, please confirm"
Selected: REQ-042 / SC-042-01 [expired-token]
Command: ["go" "test" "-json" ...]
Timeout: 60 seconds
Execution: trusted local process with network access
Approval: 7be0...
```

A request runs nothing by itself. Read the command and the execution mode, and
use the reason only as context: the agent wrote it. The approval digest covers
the request, the commit, the profile, the command, the executable and the
environment. The approved run records the same evidence as
[vt verify](verify.md) and stores the result and evidence ID of each check in
the request, where the agent reads them.

| State | Meaning |
| --- | --- |
| `PENDING` | Waits for a decision. |
| `STARTED` | An approved run is in progress, or its process ended without recording an outcome. |
| `COMPLETED` | Every check ran. Read each result: completed does not mean passed. |
| `INTERRUPTED` | The run stopped early. Results recorded before that are kept. |
| `REJECTED` | Declined with `--reject`. |
| `STALE` | Pending, but made for another commit. It cannot be approved. |

## Exit codes

0 on success and 1 on error, including an approved run with a check that did not pass.

## Common errors

`approval does not match` means that the digest belongs to another request, or
that the executable, environment or configuration changed since the review.
Review the request again. A decided request cannot run again: ask the agent for
a new one, or use `vt verify`.

## Related commands

[vt mcp serve](mcp.md) · [vt verify](verify.md) · [Command index](README.md) · [Troubleshooting](../troubleshooting.md)
