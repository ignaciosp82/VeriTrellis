# vt release verify

Assess a release candidate against the previous release from recorded evidence.

## Usage

```text
vt release verify --base <revision> [--target <revision>] [--policy <file>] [--report-url <url>] [--format text|json]
```

## Arguments and options

| Argument | Meaning |
| --- | --- |
| `--base` | Required. Previous release, as a tag, branch or commit. It must be an ancestor of the target. |
| `--target` | Optional. Release candidate, HEAD by default. It must resolve to the checked-out commit. |
| `--policy` | Optional [quality gate](../quality-gates.md) policy with release thresholds and exceptions. |
| `--report-url` | Optional relative path or HTTPS URL of the HTML report, used to link each evidence record. |
| `--format` | Optional. Use text (default) or json. |

## Prerequisites

Check out the candidate in a clean worktree and record its evidence, and the evidence of the base, in the same database. Evidence from other jobs can be brought in with [vt evidence import](evidence-import.md). The command reads existing evidence: it runs no tests and publishes, tags or signs nothing.

Before assessment, vt compares the candidate sources with the imported requirements and criteria in a read-only transaction. If they differ, the decision is `INCOMPLETE` (exit 2). The scope counts describe the sources. State counts and evidence remain empty until you review `vt requirements import`, resolve conflicts and run `vt requirements import --apply`. Retry on the same commit.

## Decision

Both revisions are resolved to commits and shown next to the names you gave. Only evidence recorded at the target commit counts.

| Decision | Exit | Meaning |
| --- | --- | --- |
| APPROVED | 0 | Every criterion has current evidence and the release policy passed. |
| REJECTED | 1 | The policy failed, for example with a confirmed regression or a failing criterion, or failures already make its minimum unreachable. |
| INCOMPLETE | 2 | Required evidence is missing at the target, there are no requirements, or the policy is indeterminate. |
| | 3 | Command error, such as an unknown revision, a dirty worktree or a target that is not checked out. |

Without `--policy`, a release needs 100 percent verified requirements and no confirmed regressions. A policy keeps the thresholds it sets and gets these defaults for the rules it omits. Its exceptions can waive a confirmed violation until they expire, but missing evidence always blocks approval.

The assessment lists the scope (changed files, files with unknown impact, potentially affected requirements), requirement and criterion counts, regressions with their base and target evidence, failing checks, missing evidence with its reason, the gate rules and every current evidence record with its commit, signer for imported bundles, report anchor and link.

## Verified scope changes

Run `vt requirements import --apply` on clean checkouts of both commits in the same database. This records the scope at each revision. Evidence bundles alone do not include the base import snapshot.

The assessment lists passing automated checks separately under `scope_changes` in JSON and **Verified scope changes** in text. These checks do not count as regressions or gaps in the release comparison.

- `ADDED` requires stable requirement and criterion IDs, a base import that omits that criterion and current passing evidence at the target. An extra check on an existing criterion still needs a baseline.
- `REVISED` requires passes at both commits. VeriTrellis reads the original specification from Git at the same path (up to 16 MiB) and checks that restoring the criterion title and body alone makes the base evidence match the verification plan. Both evidence references are included.

If the base import is unknown, the original definition cannot be established or the execution context also changed, the unresolved comparison still blocks approval. The [gate and badges](../quality-gates.md#changes-in-scope) use the same proof. `vt report` preserves the original comparison.

## Examples

```sh
git checkout v0.11.0-rc.2
vt release verify --base v0.10.0 --target v0.11.0-rc.2 --policy release.toml --report-url report.html
vt release verify --base v0.10.0 --format json > ../release-assessment.json
```

## Example output

```text
Release REJECTED: v1.0.0 (3b9ad402e0c2) -> v1.1.0-rc.2 (8a5899672a0f)
Reason: minimum_verified_percentage failed: observed 0, threshold 100
Reason: maximum_regressions failed: observed 1, threshold 0
Scope: 2 changed files, 2 with unknown impact, 0 potentially affected requirements
Requirements: 1 (VERIFIED 0, FAILED 1, PARTIALLY_VERIFIED 0, NEEDS_REVIEW 0)
Criteria: 2 (VERIFIED 1, FAILED 1, PENDING 0)
Verified scope changes: 0
Regressions: 1
  REGRESSION REQ-001 / SC-001 behavior [behavior] base evidence 1 PASSED target evidence 3 FAILED
Failures: 1
  FAILED REQ-001 / SC-001 behavior [behavior] target evidence 3 FAILED
Missing evidence: 0
Gate: FAILED
  minimum_verified_percentage FAILED observed=0 threshold=100
  maximum_regressions FAILED observed=1 threshold=0
Evidence: 2 current records at 8a5899672a0f (1 manual, 0 imported)
```

## Common errors

For `check out the target before verifying it`, run the command from a checkout of the candidate. For INCOMPLETE, run [vt verify](verify.md) on the target or import its evidence, and record pending manual reviews. A base that is not an ancestor of the target is rejected as a command error.

## Related commands

[vt gate](gate.md) · [vt diff](diff.md) · [vt report](report.md) · [Command index](README.md) · [Troubleshooting](../troubleshooting.md)
