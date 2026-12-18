# vt diff

Compare revisions and identify affected checks and regressions.

## Usage

```text
vt diff [--base <revision>] [--format text|json]
```

## Arguments and options

| Argument | Meaning |
| --- | --- |
| `--base` | Optional ancestor revision. Defaults to git.base_revision or the first parent. |
| `--format` | Optional. Use text (default) or json. |

## Prerequisites

Use a clean checkout with an accessible ancestor. Record both revisions in one database for comparable outcomes.

## Removals

Import the base and head from clean Git checkouts into the same database. The comparison lists removed requirements and criteria separately from failed checks in the `removed` array. Without a recorded base import, removals cannot be inferred. For databases created before schema 6, reimport the base first to capture its membership.

## Dependency graph

With [`impact.graph`](../configuration.md#dependency-graph) configured, the comparison also lists criteria reached through reverse dependencies as `Inferred`, each once with the changed file and the shortest path. Checks carry `impact` (`explicit` or `inferred`) and `impact_path` in JSON. `potentially_affected` keeps only explicit links. Unknown files show a reason: `not in graph` or `no linked dependents`.

```text
Unknown impact: notes.txt (not in graph)
Inferred: STO-002 / STO-002-01 via src/money.mjs (money) used by cart (src/cart.mjs)
```

## Examples

```sh
vt diff --base HEAD~1
vt diff --base HEAD~1 --format json
```

## Example output

```text
Changed file: M discount.mjs
```

## Exit codes

0 on success and 1 on error.

## Common errors

Fetch missing history for a shallow checkout. Unknown impact indicates missing explicit links or graph data. Review those files before using changed selection. An invalid or uncommitted graph at the head revision stops the command. A graph that is invalid only at the base is ignored with a `Dependency graph warning` line.

## Related commands

[vt verify](verify.md) · [Command index](README.md) · [Troubleshooting](../troubleshooting.md)
