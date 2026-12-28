# vt verify

Preview and approve automated checks.

## Usage

```text
vt verify --requirement <id> --criterion <id> [--profile <name>] MODE
vt verify --all [--isolated] MODE
vt verify --changed [--isolated] [--base <revision>] [--explicit-only] MODE
MODE = --dry-run [--format text|json] | --approve <digest>
```

## Arguments and options

| Argument | Meaning |
| --- | --- |
| `--requirement` | Requirement ID for a single check. |
| `--criterion` | Criterion ID for a single check. |
| `--profile` | Optional when exactly one check matches. Choose a concrete profile or a [reusable group](../configuration.md#automatic-selector-resolution) covering one mapped check. |
| `--all` | Select all configured automated checks. Review blocked and excluded entries. |
| `--isolated` | With `--all` or `--changed`, run distinct Go, pytest and JUnit XML cases separately. Identical checks can still share a launch. This flag does not change Docker or networking policy. |
| `--changed` | Select checks affected by explicit links to changed files and, with a [dependency graph](../configuration.md#dependency-graph), checks inferred through dependencies. Unlinked files can have unknown impact. |
| `--explicit-only` | Only with changed selection. Skip inferred checks; they stay listed in the comparison. An invalid dependency graph does not block this selection. |
| `--base` | Optional ancestor revision. Defaults to git.base_revision or the first parent. Only with changed selection. |
| `--dry-run` | Preview commands and obtain the approval digest. |
| `--format` | Preview only. Use text (default) or json. |
| `--approve` | Execute the reviewed plan using its exact digest. |

## Prerequisites

Start at the Git worktree root. Use a clean commit, [mapped tests](../test-mappings.md) and an authorized [runner](../configuration.md). Choose one selection and one mode. Review every command, timeout and execution environment before approving.

## Examples

For [grouped checks](../configuration.md#grouping-checks), inspect the `Group` line or the `group` array on each grouped JSON check. Each member shows the same command. To investigate shared state or a timeout, preview again with `--isolated` and use the new digest with the same flags.

```sh
vt verify --all --dry-run --format json
vt verify --all --approve DIGEST_FROM_PREVIEW
vt verify --changed --isolated --dry-run --format json
vt verify --changed --base HEAD~1 --dry-run
vt verify --changed --explicit-only --dry-run
vt verify --requirement DIS-001 --criterion DIS-001-01 --profile negative-discount --dry-run
```

## Example output

```text
Result: PASSED DIS-001 / DIS-001-01 [negative-discount], evidence 1
```

A batch (`--all` or `--changed`) runs each distinct check command once. Criteria that share a profile on the same snapshot, with the same command, environment, selector, result format and timeout, reuse that run's outcome, and each criterion still gets its own evidence record. Before a shared command starts, VeriTrellis prepares every check that shares it again from one snapshot of the project; if any of them changed after approval, the command does not start and nothing is recorded. Afterwards the whole group is recorded in one transaction. If a later group fails to commit, earlier groups remain available in [history](history.md). Check [partial runs](history-status.md) before repeating a command. The final line reports the shared runs.

```text
Ran 61 distinct check commands for 157 checks.
```

A [`govulncheck`](../dependency-scanning.md#go-modules-with-govulncheck) result lists the database timestamp, called symbols, callers and available fixes. Uncalled advisories are informational.

An [`osv-scanner`](../configuration.md#osv-scanner-reports) check prints its scan under the result, highest severity first, or the reason it could not be judged:

```text
Result: FAILED SEC-001 / SEC-001-02 [violation], evidence 2
  Scan: 1 package, 1 finding, 1 at or above high
    lodash 4.17.20: GHSA-35jh-r3h4-6jhm (high)
```

A [`mutation-json`](../configuration.md#mutation-reports) check prints its score, one count per mutant status and the mutants that survived or had no coverage. This example uses the [weakened test suite](../../examples/mutation-report/README.md#weaken-the-tests).

```text
Result: FAILED DSC-001 / DSC-001-01 [discount-mutations], evidence 2
  Mutation score: 66.66% (minimum 80%), 4 killed, 2 survived, 1 without coverage · StrykerJS 10.2.0
    Survived discount.mjs:2:7 ConditionalExpression -> true, covered by discount.test.mjs
    Survived discount.mjs:2:7 EqualityOperator -> discount <= 0, covered by discount.test.mjs
    NoCoverage discount.mjs:3:10 ArithmeticOperator -> price + discount
```

A changed preview with a dependency graph marks inferred checks and compares the subset with all runnable checks:

```text
Selected: STO-003 / STO-003-01 [receipt-total] (inferred via src/money.mjs (money) used by cart, used by checkout (src/checkout.mjs))
Selected 3 of 4 runnable checks: 1 explicit, 2 inferred; 2 files with unknown impact.
```

## Exit codes

0 for a successful preview or passing execution. 1 for blocked plans, errors or nonpassing execution.

## Common errors

A stale digest requires a new preview. For blocked profiles check the [execution policy](../security.md). A changed selection may be empty.

## Related commands

[vt status](status.md) · [Command index](README.md) · [Troubleshooting](../troubleshooting.md)
