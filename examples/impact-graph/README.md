# Indirect impact example

A small store where four requirements are linked to their own files, and a shared `src/money.mjs` is linked to none. [`dependencies.json`](dependencies.json) declares who depends on whom, including a cycle between `cart` and `checkout`. See [dependency graph](../../docs/configuration.md#dependency-graph).

| Module | Depends on | Linked criterion |
| --- | --- | --- |
| money | | none |
| discount | money | STO-001-01 |
| cart | money, checkout | STO-002-01 |
| checkout | cart | STO-003-01 |
| catalog | | STO-004-01 |
| log | money | none |

## Try it

Copy the folder into a new Git repository, then:

```sh
vt init
git add -A && git commit -m baseline
vt requirements import --apply
echo "// rounding change" >> src/money.mjs && git commit -am "Change money"
vt diff
vt verify --changed --dry-run
```

The changed money module has no explicit link, so without the graph it would only appear as unknown impact. With the graph:

```text
Inferred: STO-001 / STO-001-01 via src/money.mjs (money) used by discount (src/discount.mjs)
Inferred: STO-002 / STO-002-01 via src/money.mjs (money) used by cart (src/cart.mjs)
Inferred: STO-003 / STO-003-01 via src/money.mjs (money) used by cart, used by checkout (src/checkout.mjs)
Selected 3 of 4 runnable checks: 0 explicit, 3 inferred; 0 files with unknown impact.
```

The catalog check is not selected because nothing it links depends on money. Run `vt verify --all --dry-run` to compare with a full run, and `--explicit-only` to skip inferred checks. A change to `src/log.mjs` stays unknown with the reason `no linked dependents`.

The profiles run `node --test` on [store.test.mjs](store.test.mjs) and require Node.js.
