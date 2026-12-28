# Mutation report example

This example verifies that the unit tests of a small function detect changes to it. [StrykerJS](https://stryker-mutator.io) mutates `discount.mjs`, runs the tests against each mutant and writes a JSON report that vt reads with `result_format = "mutation-json"`. It needs Node.js 22 or later.

`DSC-001-01` maps to the selector `discount.mjs`, the mutated file. The profile passes when at least 80% of the killed and survived mutants were killed, the `mutation.minimum_score` in `veritrellis.toml`.

## Verify

Copy this directory into its own Git repository. Install the tools and commit the files, including the generated `package-lock.json`.

```sh
npm install
git add .
git commit -m "Mutation example"
vt init
vt requirements import --apply
vt verify --requirement DSC-001 --criterion DSC-001-01 --profile discount-mutations --dry-run
vt verify --requirement DSC-001 --criterion DSC-001-01 --profile discount-mutations --approve DIGEST_FROM_PREVIEW
```

The run passes with one survivor, because no test applies a discount of exactly zero:

```text
Result: PASSED
Mutation score: 85.71% (minimum 80%), 6 killed, 1 survived, 0 without coverage · StrykerJS 10.2.0
  Survived discount.mjs:2:7 EqualityOperator -> discount <= 0, covered by discount.test.mjs
```

## Weaken the tests

Delete the test `subtracts the discount`, commit and verify again with a new preview. The unit tests still pass, but vt records `FAILED` and lists the subtraction as a mutant without coverage. A run with Node.js 24.22.3 and StrykerJS 10.2.0 scored 66.66% (4 killed, 2 survived, 1 without coverage). The exact score can vary with the installed dependencies. `vt report --base <passing-commit>` shows the regression.

`fixtures/` holds historical reports without the tool configuration and branding. The weak fixture scores 50% (3 killed, 3 survived, 1 without coverage). VeriTrellis's own tests read them, so CI does not need Stryker. See [Mutation reports](../../docs/configuration.md#mutation-reports) for every rule.
