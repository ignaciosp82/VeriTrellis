# JUnit XML example

This example verifies two cart scenarios case by case from the JUnit XML report of Node's built-in test runner. It needs only Node.js 22 or later. The same `junit-xml` result format works with any tool that writes JUnit XML; see [JUnit XML reports](../../docs/configuration.md#junit-xml-reports) for Jest, Vitest, pytest, gotestsum, Maven and Gradle.

OpenSpec scenarios `CART-001-01` and `CART-001-02` map to the selectors `test::adds item prices` and `test::applies a percentage coupon`. Node writes top-level tests with `classname="test"`, so each selector is `test::` followed by the test name. Recent Node releases use the suite name as `classname` for tests inside `describe()`, which is why the example keeps its tests at the top level. Each profile runs only its case with `--test-name-pattern` and writes the report to `{report_dir}`, the empty directory vt creates for the run.

## Verify and catch a regression

Copy this directory into its own Git repository and commit the files.

```sh
vt init
vt requirements import --apply
vt verify --requirement CART-001 --criterion CART-001-02 --profile cart-coupon --dry-run
vt verify --requirement CART-001 --criterion CART-001-02 --profile cart-coupon --approve DIGEST_FROM_PREVIEW
```

The preview shows `{report_dir}` in the command and `Result format: junit-xml`. Repeat for `CART-001-01` with the `cart-total` profile. Both pass.

Change `applyCoupon` in `cart.mjs` to return `amount - percent`, commit, and verify `CART-001-02` again with a new preview. The report marks the case with `<failure>` and Node exits with code 1, so vt records `FAILED`. `vt report --base <passing-commit>` shows the regression. `CART-001-01` still passes.

## Find a selector

Run the profile's command once by hand with a real directory in place of `{report_dir}` and read the `classname` and `name` attributes of the `testcase` you want:

```sh
node --test --test-reporter=junit --test-reporter-destination=report.xml cart.test.mjs
```

Delete `report.xml` before verifying, because vt requires a clean worktree.
