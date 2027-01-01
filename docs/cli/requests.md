# vt requests

Review, approve and audit what agents request through MCP: verification runs, test links and manual reviews.

## Usage

```text
vt requests [--all] [--format text|json]
vt requests --id <id> [--approve <digest> [--author <name>] | --reject] [--format text|json]
```

## Arguments and options

| Argument | Meaning |
| --- | --- |
| `--all` | List every recorded request, including decided and stale ones. By default only pending requests appear. |
| `--id` | Show one request. A pending request also shows exactly what an approval would do and its digest. |
| `--approve` | Carry out the request with the digest from its review. |
| `--author` | Your name, required to approve a manual review and rejected for other requests. |
| `--reject` | Decline the request. |
| `--format` | `text` (default) or `json`. |

## Prerequisites

Let agents record requests with a [setting](../configuration.md#agent-requests) in `veritrellis.toml` and connect [the MCP server](mcp.md). Reviewing a verification or a manual review needs the same clean Git revision as `vt verify`. A test link only needs the same commit.

Approvals are bound to the resolved workspace, database location, request contents and reviewed action. Review again after upgrading, moving the workspace or copying its database. If HEAD changes, request a new proposal for the current revision. A stale, changed or previously claimed request cannot be approved with the original digest. MCP permissions control agent access. A person can still inspect and reject stored requests after disabling MCP tools.

## Examples

```sh
vt requests
vt requests --id 9f2c41d07ab3
vt requests --id 9f2c41d07ab3 --approve <digest>
vt requests --id 51c0be88f3d2 --approve <digest> --author "Reviewer"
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

Compatible checks of a [reusable group](../configuration.md#grouping-checks)
share one launch, shown in the `Group` line. The digest covers the exact group,
and each check still gets its own result. A request with the line `Isolated` runs
them separately. `Excluded` lines show what the agent's selection covers but
cannot run, such as a criterion without tests.

### Test links

A `mapping` proposal links existing tests to a criterion. The review shows the diff
of the mapping file:

```text
Tests: ["tests/test_auth.py::test_expired"]
Note: no profile runs "tests/test_auth.py::test_expired", so the criterion stays pending until you add one
--- a/test-mappings.yaml
+++ b/test-mappings.yaml
@@ -4,3 +4,4 @@
       - id: SC-042-01
         tests:
           - "example.com/app/auth::TestExpired"
+          - "tests/test_auth.py::test_expired"
```

Check that the test asserts the behavior of the criterion. Approving writes that
change and nothing else. Commit it yourself, then verify the criterion: the link is
not evidence. You can decide several proposals before committing. Each approval
covers the current content of the file, so review the next one after the
previous is applied.

A note warns you when verification would block the new link, for example because
two reusable groups match the test.

### Manual reviews

A `manual-evidence` proposal is a draft with a result and observations. Approve it
only if you checked them yourself, with `--author` and your name. It then becomes the
same record as [vt evidence add-manual](evidence.md), and the request keeps its ID.
To change the draft, reject it and record your own review.

### Suggestions

Decisions made with [vt suggest](suggest.md) appear with the kind `suggestion`:
`COMPLETED` when the test was linked and `REJECTED` when it was dismissed.

### States

| State | Meaning |
| --- | --- |
| `PENDING` | Waits for a decision. |
| `STARTED` | An approved request is being carried out, or its process ended without recording an outcome. |
| `COMPLETED` | The request was carried out. For a verification, read each result: completed does not mean passed. |
| `INTERRUPTED` | It stopped early. Results recorded before that are kept. |
| `REJECTED` | Declined with `--reject`. |
| `STALE` | Pending, but made for another commit. It cannot be approved. |

## Exit codes

0 on success and 1 on error, including an approved run with a check that did not pass.

## Common errors

`approval does not match` means that the digest belongs to another request, or
that the executable, environment, configuration or mapping file changed since the review.
Review the request again. A decided request cannot run again: ask the agent for
a new one, or use `vt verify`. `vt cannot edit the layout of this mapping file`
means that the file uses YAML such as aliases or a one-line document: add the link by hand.

## Related commands

[vt mcp serve](mcp.md) · [vt verify](verify.md) · [Command index](README.md) · [Troubleshooting](../troubleshooting.md)
