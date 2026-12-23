# Profiles for each test runner

A profile in `veritrellis.toml` has a `selector` that matches a mapped test exactly, a `command` as an argument array (executable first, no shell), a `timeout_seconds` from 1 to 86400 and a `result_format`. Narrow each command to the mapped test, because a failure elsewhere in the run can turn a passing case into `ERROR`.

| `result_format` | Selector | Command |
| --- | --- | --- |
| `exit-code` (default) | Any project-defined name | Exit 0 passes, a normal nonzero exit fails |
| `go-test-json` | `package::TestName` | `go test -json -count=1 -run ^TestName$ ./pkg` |
| `pytest` | Exact pytest node, such as `tests/test_views.py::test_restore[compact]` | `command = ["python"]`; the interpreter needs pytest |
| `junit-xml` | `classname::name` from the report | Any tool that writes JUnit XML to `{report_dir}` |
| `mutation-json` | The mutated file or directory, such as `src/cart.ts` | A mutation tool that writes the Stryker JSON report to `{report_dir}` or `VT_REPORT_DIR`; `mutation.minimum_score` is required and decides `FAILED` |
| `govulncheck` | Module path from `go.mod` | `govulncheck -format json ./...` fails policy for called vulnerable symbols |
| `osv-scanner` | The scanned lockfile's path, such as `web/package-lock.json` | `osv-scanner scan source --all-packages --format json -L web/package-lock.json`; `security.minimum_severity` decides `FAILED` |

```toml
[profiles.negative-discount]
selector = "negative-discount"
command = ["node", "--test", "discount.test.mjs"]
result_format = "exit-code"
timeout_seconds = 30
```

## Reusable groups

A group with a `match_prefix` runs every mapped test under that prefix, so a new test needs only its mapping:

```toml
[reusable_profiles.cart]
match_prefix = "example.org/store/cart::"
command = ["go"]
result_format = "go-test-json"
timeout_seconds = 90
group_by_package = true
```

It works with `go-test-json`, `pytest` and `junit-xml`. The check is called `cart:<selector>`, and `--profile cart` selects it too. An exact profile for the same test takes precedence. If two groups match a test, choose one with `--profile`, narrow a prefix or add a named check. `group_by_package` (Go), `group_by_file` (pytest) and `group_by_command` (JUnit XML) let batches and requests run distinct tests in one process, each with its own result.

## Discover profiles

`vt profiles discover --format json` proposes reusable groups for Go and Python tests without a profile. It runs no project code. Show the person the candidates, their `ambiguities` and the diff, and run `vt profiles discover --approve <digest>` only after they accept it. An ambiguous candidate needs their choice with `--select <names>`.

`vt profiles migrate --format json` proposes moving repeated standalone profiles into reusable groups. Names, selectors and timeouts stay the same. Show the person the diff and the kept profiles, and approve only with their consent. Suggest `--change-arguments` only after explaining that comparisons with an earlier base then lack evidence for those checks.

## JUnit XML

vt creates an empty directory for each run and deletes it afterwards. Pass it with `{report_dir}` inside any argument, or read `VT_JUNIT_REPORT_DIR` from the tool's configuration. Run the command once and read the XML to find the exact `classname` and `name`, because formats change between tool versions.

| Tool | Command | Selector |
| --- | --- | --- |
| Node test runner | `node --test --test-reporter=junit --test-reporter-destination={report_dir}/node.xml --test-name-pattern=^adds item prices$ cart.test.mjs` | `test::adds item prices` |
| Vitest | `node node_modules/vitest/vitest.mjs run --reporter=junit --outputFile={report_dir}/vitest.xml -t "^cart > adds$" src/cart.test.ts` | `src/cart.test.ts::cart > adds` |
| Jest with jest-junit | `node node_modules/jest/bin/jest.js cart.test.js`, with `reporters: ["default", ["jest-junit", { outputDirectory: process.env.VT_JUNIT_REPORT_DIR }]]` in `jest.config.js` | `cart adds::cart adds` |
| pytest | `python -m pytest -p no:cacheprovider --junitxml={report_dir}/pytest.xml tests/test_cart.py::test_total` | `tests.test_cart::test_total` |
| gotestsum | `gotestsum --junitfile {report_dir}/go.xml -- -count=1 -run ^TestTotal$ ./cart` | `example.com/app/cart::TestTotal` |
| Maven Surefire | `mvn -q -B test -Dtest=CartTest#total`, with a POM profile activated by `env.VT_JUNIT_REPORT_DIR` that sets Surefire's `reportsDirectory` to it | `com.example.CartTest::total` |
| Gradle | `gradle --no-daemon test --rerun --tests com.example.CartTest.total`, with `System.getenv("VT_JUNIT_REPORT_DIR")?.let { reports.junitXml.outputLocation.set(file(it)) }` in `tasks.test` | `com.example.CartTest::total()` |
| PHPUnit | `php vendor/bin/phpunit --log-junit {report_dir}/phpunit.xml --filter testTotal$ tests/CartTest.php` | `App.Tests.CartTest::testTotal` |
| .NET with JunitXml.TestLogger | `dotnet test --filter FullyQualifiedName=App.Tests.CartTests.Total --logger junit;LogFilePath={report_dir}/dotnet.xml` | `App.Tests.CartTests::Total` |

Pitfalls:

- jest-junit reports cases excluded by `-t` as passed. Select Jest cases by test file, not by name.
- Prefer the native `pytest` format when fixture errors should stay `ERROR`: JUnit XML reports them as `error`, which vt records as `FAILED` with failure kind `error`.
- On Windows, local commands must be native executables. Call `node`, `java` or `python` directly instead of `npx`, `mvn.cmd` or `gradle.bat`.
- A missing, duplicated or rerun-only (flaky) case is recorded as `ERROR`, never as a pass.

## Other checks as profiles

Anything that exits 0 on success can be a check: an HTTP contract test against an OpenAPI document or a mutation test that must kill a mutant. For a dependency policy use `govulncheck` for Go calls or `osv-scanner` for severity. Each records `ERROR` for a broken scan instead of `FAILED`. Map each check to the criterion it proves, like any test.
