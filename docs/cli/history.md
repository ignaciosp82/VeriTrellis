# vt history

Read chronological attempts and reviews of one requirement, including retries, a verification trend across recent revisions, or the checks that both passed and failed under the same conditions.

## Usage

```text
vt history [--format text|json] <id>
vt history --trend [--limit n] [--format text|json]
vt history --flaky [--all] [--format text|json]
```

## Arguments and options

| Argument | Meaning |
| --- | --- |
| `--format` | Optional. Use text (default) or json. |
| `--trend` | Summarize verification across recent first-parent revisions instead of one requirement. |
| `--limit` | Optional with `--trend`. Number of revisions, from 1 to 1000. Default 10. |
| `--flaky` | Flag checks with mixed passing and failing attempts on the same revision and execution context instead of reading one requirement. |
| `--all` | Optional with `--flaky`. Also list consistent checks. |
| `<id>` | Required without `--trend` or `--flaky`. Imported requirement ID. Place after flags. |

## Prerequisites

Use an imported requirement in the same project database. `--trend` also needs a Git repository with at least one commit, but not a clean worktree. Previous results refer to the same check or manual criterion.

## Examples

```sh
vt history DIS-001
vt history --format json DIS-001
```

## Trend across revisions

`--trend` walks the first-parent ancestry of HEAD, oldest first. Each row shows the requirements verified over the total in scope, failed, partially verified and without evidence. The changes column marks a `GAP` when a nonempty scope has no evidence, a `regression` or `recovery` against the previous revision, and requirements or criteria added (`+`) or removed (`-`).

Only adjacent `VERIFIED` → `FAILED` and `FAILED` → `VERIFIED` outcomes count as regressions and recoveries. Partial results and gaps interrupt comparisons. An import that retires every requirement records a scope of zero until the next import. Reapply older empty imports at their original revision to record this distinction.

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

## Flaky checks

`--flaky` reads every recorded attempt of the active criteria, without running anything, and groups comparable attempts: the same check (criterion, profile and selector) on the same revision in the same execution context. Each group gets one status:

| Status | Meaning |
| --- | --- |
| `FLAKY` | Both passed and failed, with at least `quality.minimum_attempts` passing or failing attempts (default 5). |
| `UNCONFIRMED` | Both passed and failed, but with fewer attempts than the minimum. Run the same approved plan again to confirm. |
| `NO_OUTCOME` | Only timeouts, execution errors or skipped attempts. |
| `CONSISTENT` | Only passes or only failures. Counted, and listed with `--all`. |

- Timeouts and `ERROR` results are execution errors, not failures. They never make a check flaky and are listed separately, so a check that only times out is not flagged. A JUnit case that the runner reported as passing only on rerun is recorded as `ERROR` and shows up there too.
- The execution context is the approved plan of a local run: command, executable, platform, Docker image and environment. Bundles carry no environment, so imported evidence is grouped by its strict context: command, platform, executable and Docker image. Changing any of them starts a new group, so passes before an upgrade and failures after it are not mixed. Imported attempts without a strict context remain in requirement history and are excluded from flaky checks. Text output names the context when a check has several on one revision.
- Each flag lists the evidence IDs behind it in recording order. Read them with `vt history <id>`.
- To collect samples, approve the same plan several times on a clean commit, for example `for i in 1 2 3 4 5; do vt verify --requirement DIS-001 --criterion DIS-001-01 --profile negative-discount --approve DIGEST; done`. The digest stays the same while the plan does.
- Flags are informative: they do not change `vt status`, gates or badges, and no test is disabled.
- Without `--all`, vt counts every group from aggregated outcomes and reads attempts only for the listed checks. `--all` reads every attempt once.
- MCP clients read the same JSON, without `--all`, through the `get_flaky_checks` tool of [vt mcp serve](mcp.md). It returns the listed checks in pages of up to 500 (100 by default) with all their evidence IDs, plus `total` and a `next_cursor` for the next page.

```sh
vt history --flaky
```

```text
Test quality across 4 checks by revision and execution context (mixed results are flaky from 5 passing or failing attempts)
FLAKY        DIS-001 / DIS-001-01 [negative-discount] at 3f1c2a9d0  3 passed, 2 failed  evidence 4 PASSED, 5 FAILED, 6 PASSED, 7 FAILED, 8 PASSED
UNCONFIRMED  DIS-002 / DIS-002-01 [rounding] at 3f1c2a9d0  1 passed, 1 failed; 3 more to confirm  evidence 9 PASSED, 10 FAILED
Execution errors, not counted as passes or failures:
  DIS-003 / DIS-003-01 [checkout] at 3f1c2a9d0  2 timeouts of 2 attempts  evidence 11 TIMEOUT, 12 TIMEOUT
Summary: 1 flaky, 1 unconfirmed, 1 without outcome, 1 consistent.
Inspect the attempts with vt history <id>.
```

JSON output has `minimum_attempts`, `counts` per status over every group, and `checks` with the status, requirement, criterion, profile, selector, revision, `context`, the number of `contexts` of that check on the revision, counts of attempts, passes, failures, timeouts, errors and skips, and the `evidence` behind them.

## Example output

```text
Verification history for DIS-001 Reject negative discounts
```

## Exit codes

0 on success and 1 on error.

## Storage diagnostics

Use [vt history status](history-status.md) for run counts and [vt history stats](history-stats.md) for storage. Use [vt history doctor](history-doctor.md) for security observations. For a requirement named `doctor`, use `vt history -- doctor`. For a requirement named `stats` or `status`, use `vt history -- stats` or `vt history -- status`.

## Common errors

An empty history means this database has no recorded evidence for the requirement. Check the configured storage path. `--all` without `--flaky`, or `--flaky` with `--trend`, `--limit` or a requirement ID, is rejected.

## Related commands

[vt status](status.md) · [Command index](README.md) · [Troubleshooting](../troubleshooting.md)
