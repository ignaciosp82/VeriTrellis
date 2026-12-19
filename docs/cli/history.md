# vt history

Read chronological attempts and reviews of one requirement, including retries, or a verification trend across recent revisions.

## Usage

```text
vt history [--format text|json] <id>
vt history --trend [--limit n] [--format text|json]
```

## Arguments and options

| Argument | Meaning |
| --- | --- |
| `--format` | Optional. Use text (default) or json. |
| `--trend` | Summarize verification across recent first-parent revisions instead of one requirement. |
| `--limit` | Optional with `--trend`. Number of revisions, from 1 to 1000. Default 10. |
| `<id>` | Required without `--trend`. Imported requirement ID. Place after flags. |

## Prerequisites

Use an imported requirement in the same project database. `--trend` also needs a Git repository with at least one commit, but not a clean worktree. Previous results refer to the same check or manual criterion.

## Examples

```sh
vt history DIS-001
vt history --format json DIS-001
```

## Trend across revisions

`--trend` walks the first-parent ancestry of HEAD, oldest first. Each row shows the requirements verified over the total in scope, failed, partially verified and without evidence. The changes column marks a `GAP` when the revision has no evidence at all, a `regression` or `recovery` against the previous revision, and requirements or criteria added (`+`) or removed (`-`).

- The latest attempt of each check and the latest review of each criterion decide, so retries do not inflate counts. Use `vt history <id>` to see every attempt. JSON output lists the deciding evidence IDs per requirement.
- The trend shows the outcome recorded at each revision. Use [vt diff](diff.md) to check whether that evidence still matches the current configuration.
- Scope comes from the import made on that revision, or from the previous revision on the path. Revisions before any recorded import use the current import and say `scope: current import`.
- No outcome is inferred across a gap, and revisions verified with `vt verify --changed` show unselected requirements without evidence.

- MCP clients read the same JSON through the `get_verification_trend` tool of [vt mcp serve](mcp.md), limited to 100 revisions.

```sh
vt history --trend --limit 5
```

```text
Verification trend along 4 first-parent revisions of 3f1c2a9d0 (oldest first)
REVISION  VERIFIED  FAILED  PARTIAL  NO EVIDENCE  CHANGES
8d0e4b1c7 1/1       0       0        0
5a7f3e2b9 0/1       1       0        0            regression DIS-001
c41d9a6e3 1/1       0       0        0            recovery DIS-001
3f1c2a9d0 1/2       0       0        1            +DIS-002
Inspect the attempts behind a requirement with vt history <id>.
```

## Example output

```text
Verification history for DIS-001 Reject negative discounts
```

## Exit codes

0 on success and 1 on error.

## Common errors

An empty history means this database has no recorded evidence for the requirement. Check the configured storage path.

## Related commands

[vt status](status.md) · [Command index](README.md) · [Troubleshooting](../troubleshooting.md)
