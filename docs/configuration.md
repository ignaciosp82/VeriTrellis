# Project configuration

Run [vt init](cli/init.md) from the project root. Edit the existing `veritrellis.toml` tables in place. Commit the configuration and mappings. Keep the local SQLite database outside version control.

## JavaScript example

The following settings use the files in the [discount example](../examples/downstream-js/). Local execution requires trust in the project and its dependencies.

```toml
[project]
name = "discount"
root = "."

[storage]
database = ".veritrellis/state.db"

[paths]
importer = "openspec"
specifications = ["openspec/specs/discounts/spec.md"]
mappings = ["test-mappings.yaml"]

[git]
base_revision = "HEAD^"

[security]
execution_mode = "local"
allow_network = true

[profiles.negative-discount]
selector = "negative-discount"
command = ["node", "--test", "discount.test.mjs"]
timeout_seconds = 30
result_format = "exit-code"
```

## Settings

| Key | Behavior |
| --- | --- |
| `project.name`, `project.root` | Defaults to the directory name and `.`. Keep the root at `.`. |
| `project.id` | Stable project identity written by `vt init`. Required to export or import [evidence bundles](#evidence-portability). Keep it when copying or forking the configuration only if the evidence should be shared. |
| `storage.database` | Project-relative SQLite path, default `.veritrellis/state.db`. Changing it selects another history. |
| `paths.specifications` | Project-relative source paths or supported patterns. OpenSpec discovery uses `openspec/specs/`. |
| `paths.importer` | Defaults to `auto`. See [supported formats and conventions](architecture.md#select-an-importer). |
| `paths.mappings` | List of [YAML mapping files](test-mappings.md). |
| `git.base_revision` | Default comparison ancestor. The first parent is used when unset. Regression gates require an explicit base. |
| `security.execution_mode`, `security.allow_network` | Explicitly choose trusted local execution with true or Docker with false. |
| `security.minimum_severity` | Lowest advisory severity that fails an [`osv-scanner` profile](#osv-scanner-reports): `low` (default), `moderate`, `high` or `critical`. |
| `quality.minimum_attempts` | Passing or failing attempts a check with mixed results needs before [`vt history --flaky`](cli/history.md#flaky-checks) flags it as `FLAKY`, from 2 to 1000. Default 5. |
| `mutation.minimum_score` | Lowest mutation score, as a whole percentage from 1 to 100, that passes a [`mutation-json` profile](#mutation-reports). It has no default, and those profiles are blocked until you set it. |
| `mcp.allow_verification_requests` | Lets MCP clients [ask for verification runs](#agent-requests) that a person approves. Defaults to `false`. |
| `mcp.allow_mapping_proposals` | Lets MCP clients [propose test links](#agent-requests) that a person applies. Defaults to `false`. |
| `mcp.allow_manual_evidence_proposals` | Lets MCP clients [draft manual reviews](#agent-requests) that a person confirms. Defaults to `false`. |
| `suggestions.provider` | Source of [test suggestions](cli/suggest.md). `local`, the default and only value, compares words on your machine and sends nothing. Any other value is blocked. |
| `impact.graph` | Optional project-relative JSON [dependency graph](#dependency-graph), committed with the code. Changed selection also follows reverse dependencies. |
| `evidence.trust.match`, `evidence.trust.keys` | Which signers may supply imported evidence and how closely it must match this workspace. See [evidence portability](#evidence-portability). |

## Profiles

Each named profile has a selector matching a mapped test, an argument array and a timeout of 1–86400 seconds. Separate the executable and its arguments. Review the resolved command using [vt verify](cli/verify.md).

| result_format | Selector and command |
| --- | --- |
| `exit-code` (default) | A project-defined selector. Exit zero passes and a normal nonzero exit fails. |
| `go-test-json` | Use `package::TestName` and a matching `go test -json -count=1 -run ...` invocation. See [project profiles](../verification/verification.toml). |
| `pytest` | Use an exact node such as `tests/test_views.py::test_restore[compact]`. Set `command = ["python"]`. The interpreter must have pytest installed. |
| `junit-xml` | Use `classname::name` from the report. The command writes JUnit XML to `{report_dir}` or `VT_JUNIT_REPORT_DIR`. See [JUnit XML reports](#junit-xml-reports). |
| `mutation-json` | Use the mutated file or directory, such as `src/cart.ts`. The command writes one mutation testing JSON report to `{report_dir}` or `VT_REPORT_DIR`. See [Mutation reports](#mutation-reports). |
| `govulncheck` | Use the module path from `go.mod` and run a [source scan](dependency-scanning.md#go-modules-with-govulncheck) at symbol level with JSON output. |
| `osv-scanner` | Use the scanned lockfile's path, such as `web/package-lock.json`. The command runs OSV-Scanner with `--format json --all-packages -L` on that file. See [OSV-Scanner reports](#osv-scanner-reports). |

### Reusable profiles

Define shared runner settings once and give each check a unique profile name. Keep the existing [security settings](security.md) for the whole project. For example, with trusted local execution enabled, add the following to `veritrellis.toml`.

```toml
[reusable_profiles.cart]
command = ["go"]
result_format = "go-test-json"
timeout_seconds = 30

[reusable_profiles.cart.checks]
add-item = { selector = "example.org/store/cart::TestAdd" }
checkout = { selector = "example.org/store/cart::TestCheckout", timeout_seconds = 90 }
```

Map the exact selector in your test mapping file. For a criterion mapped to `example.org/store/cart::TestAdd`, preview the check with `vt verify --requirement CART-001 --criterion CART-001-01 --profile add-item --dry-run`. The group name `cart` organizes settings. Each check name is a regular profile for single, full and changed verification. Adding a test requires both a named entry and a mapping. Each check starts its own process unless you turn on [grouping](#grouping-checks).

| Shared result format | Command and selector rules |
| --- | --- |
| `go-test-json` | Give only the Go executable. Use a literal import path and a top-level ASCII test name. The first example runs `go test -json -count=1 -run ^TestAdd$ example.org/store/cart`. Use a standalone profile for custom flags or subtests. |
| `pytest` | Give only the interpreter, e.g. `["python"]`. Each check supplies an exact node such as `tests/test_cart.py::test_total[empty]` to the existing pytest bridge. |
| `junit-xml` | Give a fixed [report-producing command](#junit-xml-reports). Each selector identifies a case in its output, e.g. `CartTest::total`. The selector never becomes a shell argument. |

Only `timeout_seconds` can override shared settings. Both timeouts must be in 1–86400 seconds. From 600 seconds, the Go command also gets `-timeout` with one more minute, because `go test` otherwise stops a test binary after 10 minutes. In Docker mode set a pinned `image` on the group and disable networking. Local mode forbids an image. Invalid settings and collisions with any other check or standalone profile fail configuration loading before execution.

Keep `[profiles.<name>]` for custom commands, other formats and per-test exceptions. [`vt profiles migrate`](cli/profiles-migrate.md) moves repeated profiles for you and shows the diff. To move a check by hand, preserve its name, selector and effective arguments and remove the old declaration. Changes to the revision or effective execution plan still require fresh approval. See [the self-verification configuration](../verification/verification.toml) for a working example.

### Discovering profiles

[`vt profiles discover`](cli/profiles-discover.md) reads the project's Go and Python tests and proposes groups like the ones below for those without a profile. It shows the reason for each group and the diff of `veritrellis.toml`, and adds them when you approve it.

### Automatic selector resolution

To add new tests through mappings alone, set a literal `match_prefix` on a reusable group. It must end in `::`, `/` or `.`. A group with a prefix can omit the checks table.

```toml
[reusable_profiles.store]
match_prefix = "example.org/store/cart::"
command = ["go"]
result_format = "go-test-json"
timeout_seconds = 30

[reusable_profiles.views]
match_prefix = "tests/views/"
command = ["python"]
result_format = "pytest"
timeout_seconds = 45
```

With those settings, map `example.org/store/cart::TestAdd` directly under a criterion. A preview of that criterion selects `store:example.org/store/cart::TestAdd`. The selector must also pass the runner's validation. Pytest receives an exact node as one argument. For JUnit XML use a class prefix such as `com.example.CartTest::` and a fixed report-producing command.

1. Existing standalone profiles and named checks for the exact selector take precedence. Existing batches retain all such explicit checks.
2. With one compatible group, the concrete name is `group:selector`. Single, full and changed previews show that name, selector and argument vector. Review the plan before approval.
3. For an overlap, choose a group with `--profile store` or pass the concrete name for a single check. If a criterion has multiple checks, use a concrete name. For batches, narrow the prefixes or add one named check under the preferred group.
4. Invalid selectors inside a scope and ambiguous matches block approval of a batch that selects them. A selector outside all scopes has no runner. It is excluded from full runs and reported as `NO_PROFILE` in comparisons. Add a matching scope or an explicit profile.

```sh
vt verify --requirement CART-001 --criterion CART-001-01 --dry-run
vt verify --requirement CART-001 --criterion CART-001-01 --profile store --dry-run --format json
```

### Grouping checks

A full or changed batch can run several checks of a reusable profile in one process and still record each one on its own. Grouping is optional and defaults to false. It works with named checks and automatic selector resolution.

| result_format | Setting | Checks that share a process |
| --- | --- | --- |
| `go-test-json` | `group_by_package = true` | Tests of one package |
| `pytest` | `group_by_file = true` | Nodes of one file |
| `junit-xml` | `group_by_command = true` | Cases that the same command reports |

If the command of a group fails, at least one of its checks is not `PASSED`. A `PASSED` beside a failed check is less certain: the failure can hide a problem in a shared cleanup step, which appears once you fix the failed check. The tables below say which problems vt detects for each runner.

The checks must also agree on executable, revision, environment, timeout and Docker settings. They share a single timeout. Standalone profiles and individual verification never join a group. Use [`--isolated`](cli/verify.md) for tests that need independent processes.

Review membership and arguments before approval. A changed grouping requires a new digest. Each mapping keeps its own evidence, including when several criteria use one test. The [grouping benchmark](grouping-benchmark.md) compares results, time and memory with standalone profiles.

#### Go packages

Set `group_by_package = true` on a reusable `go-test-json` group to combine distinct top-level tests during `vt verify --all` and `vt verify --changed`.

```toml
[reusable_profiles.cart]
match_prefix = "example.org/store/cart::"
command = ["go"]
result_format = "go-test-json"
timeout_seconds = 90
group_by_package = true
```

With `TestAdd` and `TestCheckout` selected, the command is `go test -json -count=1 -run ^(TestAdd|TestCheckout)$ example.org/store/cart` as an argument array. Each filter contains at most 64 distinct cases and 4096 bytes. Subtest profiles and oversized names remain separate.

Each test gets the outcome that `go test` reports for it:

| In the package run | Recorded |
| --- | --- |
| The test passes, and so does the package or another test of the group fails | `PASSED` |
| The test fails, or one of its subtests does | `FAILED` |
| The test is skipped | `SKIPPED` |
| The test does not exist, or a panic or early exit stops it | `ERROR` for that test |
| The package fails with no failed test: compilation, `TestMain`, an early exit or the `go test` time limit | `ERROR` for every test that passed or did not finish |
| The output is truncated, malformed, repeated or contradicts the exit code | `ERROR` for the group |
| The run exceeds the profile timeout | `TIMEOUT` for the group |

The exit code and the duration in each record belong to the shared process, so a `PASSED` record can show exit code 1. If the package also has a cleanup step that can fail, confirm its tests with `--isolated`.

For a cold Go build in Docker, the compiler may exhaust the 64 MiB temporary directory. If this happens, set `ENV GOTMPDIR=/work` in the runner image and pin its new image ID. This uses the existing 128 MiB work volume and leaves the network and mount restrictions in place.

#### Pytest files and JUnit XML commands

```toml
[reusable_profiles.views]
match_prefix = "tests/views/"
command = ["python"]
result_format = "pytest"
timeout_seconds = 90
group_by_file = true

[reusable_profiles.web]
match_prefix = "src/cart.test.ts::"
command = ["node", "node_modules/vitest/vitest.mjs", "run", "--reporter=junit", "--outputFile={report_dir}/vitest.xml", "src/cart.test.ts"]
result_format = "junit-xml"
timeout_seconds = 90
group_by_command = true
```

With pytest, vt collects the file and runs only the approved nodes, up to 64 nodes and 16 KiB of node IDs in each process. A JUnit XML command is fixed, so it runs the tests it always runs and vt reads up to 256 approved cases from its reports. Results of other cases are not recorded.

| In the shared run | Recorded |
| --- | --- |
| The case passes, and the command succeeds or every failed case belongs to the group | `PASSED` |
| The case passes, and the reports also hold a failed JUnit XML case outside the group | `ERROR` for that case |
| The case fails | `FAILED`, with the failure kind for JUnit XML |
| The case is skipped or, in pytest, an expected failure | `SKIPPED` |
| The case is missing, repeated or flaky, or its pytest fixture fails | `ERROR` for that case |
| A pytest fixture fails while it cleans up | `ERROR` for that test and every test that passed, because they may share the fixture |
| The report is absent or invalid, pytest cannot collect the file or is interrupted, or the exit code contradicts the results | `ERROR` for the group |
| The run exceeds the profile timeout | `TIMEOUT` for the group |

An isolated JUnit XML check needs a successful command to pass. A group is more precise: it keeps a passing case beside a failed one, as long as every failed case in the reports is also in the group. Tools report errors of the whole run as cases too, such as an unhandled error in Vitest or a broken `afterAll` hook, and any passing test may have caused them. So map every test that the command runs, or narrow the command. Some tools leave a failed hook out of the report. If another case fails in the same run, vt cannot see it, so run the command again after you fix that case.

## Dependency graph

Explicit links only cover the files you map. A shared helper that no criterion names has unknown impact. Supply a dependency graph so `vt diff`, `vt verify --changed`, `vt report` and MCP can follow it to the code that uses it. See the [impact graph example](../examples/impact-graph/).

```toml
[impact]
graph = "dependencies.json"
```

```json
{
  "version": 1,
  "modules": {
    "money": { "paths": ["src/money.mjs"] },
    "cart": { "paths": ["src/cart.mjs"], "depends_on": ["money", "checkout"] },
    "checkout": { "paths": ["src/checkout.mjs"], "depends_on": ["cart"] }
  }
}
```

- A module groups paths and lists the modules it depends on. Use one module per file for a file-level graph. Paths follow the `paths.specifications` pattern rules, including `**`. A folder such as `[id]` also matches its literal name.
- Generate the file with your own tools, such as `go list -deps -json`, madge `--json` or pydeps, and commit it. vt reads it from Git at the base and head revisions and merges both, so a dependency removed by the change still counts.
- A criterion is inferred when a module that depends, directly or transitively, on the module of a changed file covers one of its linked files: criterion, requirement or task files, the specification source or a pytest test file. A file in the same module as a changed file is also reached. Each criterion appears once with the shortest path.
- Inferred candidates never replace explicit links. `--explicit-only` limits `vt verify --changed` to explicit links.
- A changed file outside every module stays unknown as `not_in_graph`. A file whose dependents have no links stays unknown as `no_linked_dependents`. Neither is reported as unaffected.
- `vt diff`, `vt verify --changed` and MCP fail on an unknown version, a dependency on a missing module, paths outside the project, unknown fields, more than 20 000 modules, more than 10 MB, or a graph that is not committed at the head revision. A graph that is invalid only at the base revision is ignored with a "Dependency graph warning", so the commit that repairs it can still be compared. `vt verify --changed --explicit-only` does not need the graph: a graph problem is shown as "Dependency graph not used" and the explicit selection continues. `vt report`, `vt gate` and `vt badges` do not depend on the graph: they record the problem as "Dependency graph not used" and keep explicit impact.

## JUnit XML reports

Use `result_format = "junit-xml"` for any test tool that writes JUnit XML. vt creates an empty directory for each run and deletes it afterwards. Pass it to the tool with `{report_dir}` inside any argument, or read the `VT_JUNIT_REPORT_DIR` environment variable from the tool's configuration. The approved plan and the recorded command keep the placeholder. Reports never land in the checkout, so a stale report cannot be credited.

The selector is the case's `classname` and `name` attributes joined by `::`, exactly as the report writes them, with surrounding spaces trimmed. Run the command once and read the XML to find it.

```toml
[profiles.cart-total]
selector = "test::adds item prices"
command = ["node", "--test", "--test-reporter=junit", "--test-reporter-destination={report_dir}/node.xml", "--test-name-pattern=^adds item prices$", "cart.test.mjs"]
result_format = "junit-xml"
timeout_seconds = 30
```

vt reads every top-level `.xml` file in the directory and requires exactly one matching case.

| Case in the report | Exit status | Result |
| --- | --- | --- |
| No `failure`, `error` or `skipped` | 0 | `PASSED` |
| `failure` or `error` | Nonzero | `FAILED` |
| `skipped`, or a `status` or `result` attribute such as `disabled`, `notrun` or `suppressed` | 0 | `SKIPPED` |
| Missing, duplicated, flaky (passed only on rerun), or any other combination | Any | `ERROR` |

Narrow the command to the mapped case, because a failure elsewhere in the run turns a passing case into `ERROR`. Reports are limited to 128 files and 16 MiB in total. vt rejects DTDs, non-UTF-8 encodings and symbolic links.

These recipes were checked with real runs of Node 20, 22 and 24, Vitest 5, Jest 30 with jest-junit 17, pytest 9, gotestsum, Maven Surefire 3.5, Gradle 8, PHPUnit 11, .NET 8, Minitest 6 with minitest-reporters, RSpec 3, Mocha 12, Playwright 1.66, Bun, GoogleTest 1.14 and CTest. The selectors show the format each tool writes.

| Tool | Command (`command = [...]`) | Selector |
| --- | --- | --- |
| Node test runner | `node --test --test-reporter=junit --test-reporter-destination={report_dir}/node.xml --test-name-pattern=^adds item prices$ cart.test.mjs` | `test::adds item prices` |
| Vitest | `node node_modules/vitest/vitest.mjs run --reporter=junit --outputFile={report_dir}/vitest.xml -t "^cart > adds$" src/cart.test.ts` | `src/cart.test.ts::cart > adds` |
| Jest with jest-junit | `node node_modules/jest/bin/jest.js cart.test.js` and, in `jest.config.js`, `reporters: ["default", ["jest-junit", { outputDirectory: process.env.VT_JUNIT_REPORT_DIR }]]` | `cart adds::cart adds` |
| pytest | `python -m pytest -p no:cacheprovider --junitxml={report_dir}/pytest.xml tests/test_cart.py::test_total` | `tests.test_cart::test_total` |
| gotestsum | `gotestsum --junitfile {report_dir}/go.xml -- -count=1 -run ^TestTotal$ ./cart` | `example.com/app/cart::TestTotal` |
| Maven Surefire | `mvn -q -B test -Dtest=CartTest#total`, with a POM profile activated by `env.VT_JUNIT_REPORT_DIR` that sets Surefire's `reportsDirectory` to `${env.VT_JUNIT_REPORT_DIR}` | `com.example.CartTest::total` |
| Gradle | `gradle --no-daemon test --rerun --tests com.example.CartTest.total`, with `System.getenv("VT_JUNIT_REPORT_DIR")?.let { reports.junitXml.outputLocation.set(file(it)) }` in `tasks.test` | `com.example.CartTest::total()` |
| PHPUnit | `php vendor/bin/phpunit --log-junit {report_dir}/phpunit.xml --filter testTotal$ tests/CartTest.php` | `App.Tests.CartTest::testTotal` |
| .NET (xUnit, NUnit, MSTest) with the JunitXml.TestLogger package | `dotnet test --filter FullyQualifiedName=App.Tests.CartTests.Total --logger junit;LogFilePath={report_dir}/dotnet.xml` | `App.Tests.CartTests::Total` |
| Playwright | `node node_modules/@playwright/test/cli.js test --grep adds$ cart.spec.js`, with `reporter: [["junit", { outputFile: process.env.VT_JUNIT_REPORT_DIR + "/playwright.xml" }]]` in its configuration | `cart.spec.js::cart › adds` |
| Mocha | `node node_modules/mocha/bin/mocha.js --reporter xunit --reporter-option output={report_dir}/mocha.xml cart.js` | `cart::adds` |
| Minitest with minitest-reporters | `ruby test/cart_test.rb`, with `Minitest::Reporters.use! Minitest::Reporters::JUnitReporter.new(ENV["VT_JUNIT_REPORT_DIR"])` in the test helper | `CartTest::test_total` |
| RSpec with rspec_junit_formatter | `ruby -S rspec --require rspec_junit_formatter --format RspecJunitFormatter --out {report_dir}/rspec.xml spec/cart_spec.rb` | `spec.cart_spec::Cart adds` |
| GoogleTest | `build/cart_test --gtest_filter=Cart.Adds --gtest_output=xml:{report_dir}/gtest.xml` | `Cart::Adds` |

Report formats change between tool versions, so always read the selector from a real report. For example, Node 22 writes tests inside `describe()` with `classname="test"`, while Node 24 uses the suite name. Data-driven cases carry their parameters in the name, such as `testRate with data set #1` in PHPUnit or `Rate(r: 20)` in .NET.

Some versions of jest-junit write cases excluded by `-t` as if they passed. Select Jest cases by test file, not by name, so every reported case really ran. Prefer the native `pytest` format for pytest when fixture errors should stay `ERROR`: JUnit XML reports them as `error`, which vt counts as `FAILED`. On Windows, local commands must be native `.exe` files, so call `node`, `java` or `python` directly rather than `npx`, `mvn.cmd` or `gradle.bat` wrappers.

jest-junit also writes a `test.todo` like a passing case and leaves it out of the suite's `tests` count. When a suite lists more cases than it counts, vt cannot tell that todo from a test that took 0 ms, so both give `ERROR`. Keep `test.todo` out of files with mapped tests.

Turn off retries for mapped tests. Vitest, Jest, Mocha and Playwright report a case that passed on a retry like any other pass, while Surefire and Bun mark it as flaky.

A failed case keeps the outcome `FAILED` whether the report used a `<failure>` element (usually a failed assertion) or an `<error>` element (usually an unexpected exception or a broken fixture). vt records which one as the failure kind and shows it as `FAILED (failure)` or `FAILED (error)` in `vt verify`, `vt status`, `vt history` and reports, and as `failure_kind` in JSON output. Node, Vitest, Jest and gotestsum write only `failure`.

In Docker, `{report_dir}` and `VT_JUNIT_REPORT_DIR` point to `/tmp/vt-junit` inside the container. The command's standard output goes to standard error and vt receives the report directory as an archive.

## Mutation reports

A mutation testing tool changes the code in small ways and checks whether the tests notice. Use `result_format = "mutation-json"` to record its score as evidence. vt reads the [mutation testing report schema](https://github.com/stryker-mutator/mutation-testing-elements/tree/master/packages/report-schema), versions 1 and 2, which StrykerJS, Stryker.NET and Stryker4s write with their JSON reporter. vt does not generate mutations.

```toml
[mutation]
minimum_score = 80

[profiles.cart-mutations]
selector = "src/cart.ts"
command = ["node", "node_modules/@stryker-mutator/core/bin/stryker.js", "run", "--mutate", "src/cart.ts"]
result_format = "mutation-json"
timeout_seconds = 900
```

The selector is the mutated file or directory, relative to the project root. The criterion must map it explicitly like any test. A report that covers a file outside it, or another checkout, gives `ERROR`.

As with JUnit XML, vt creates an empty directory for each run, passes it as `{report_dir}` and `VT_REPORT_DIR`, and deletes it afterwards. StrykerJS sets the report path in its configuration file:

```js
reporters: ['json', 'clear-text'],
jsonReporter: { fileName: `${process.env.VT_REPORT_DIR ?? 'reports'}/mutation.json` },
```

The score is killed / (killed + survived), rounded down to two decimals for display and compared exactly with `mutation.minimum_score`. Mutants without coverage, timeouts, compile errors and ignored mutants do not enter the score and are counted separately. Stryker's own total score also counts timeouts as detected and mutants without coverage as undetected, so the two numbers can differ.

| Report | Result |
| --- | --- |
| Score at or above the minimum, exit 0 | `PASSED` |
| Score below the minimum | `FAILED` |
| Pending mutants or mutants with runtime errors, even if every scored mutant was killed | `ERROR` (incomplete run) |
| No killed or survived mutant | `ERROR` (unknown score) |
| Score at or above the minimum, nonzero exit | `ERROR` |
| No report, several reports, more than 32 MiB, or an invalid report | `ERROR` |

The evidence keeps the tool and its version, every count, and up to 100 mutants that survived, had no coverage or have no verdict, with file, line, column, mutator, replacement and up to 5 covering tests. `omitted` counts the rest. Reports, JSON output, MCP and [evidence bundles](#evidence-portability) carry the same summary under `mutation`. Its evidence type is `analysis`, so it does not count as a direct test. [`vt badges`](cli/badges.md) shows the score of the revision.

Add the tool's temporary files, such as `.stryker-tmp/`, to `.gitignore`, because vt requires a clean worktree. In Docker, the report directory is `/tmp/vt-report`. See the [StrykerJS example](../examples/mutation-report/).

## Agent requests

By default `vt mcp serve` only answers queries. Each of these settings lets agents record one kind of request:

```toml
[mcp]
allow_verification_requests = true
allow_mapping_proposals = true
allow_manual_evidence_proposals = true
```

| Setting | MCP tool | What a person approves |
| --- | --- | --- |
| `allow_verification_requests` | `request_verification`, `preview_verification` | A run of configured checks of a requirement, with the execution policy of `vt verify`. The request cannot carry a command. |
| `allow_mapping_proposals` | `propose_mapping` | The exact diff that links existing tests to a criterion. |
| `allow_manual_evidence_proposals` | `propose_manual_evidence` | A drafted manual review, recorded under the name of the person who confirms it. |

A request waits until a person decides it with [vt requests](cli/requests.md). The server never runs checks, edits files or records evidence. Each setting also enables `get_request` for that kind of request. A read requires the corresponding permission at session startup and at lookup. Disabling a permission preserves existing rows for human review. Knowing an ID does not grant access to another kind or project.

A verification request follows the same [selector resolution](#automatic-selector-resolution) as `vt verify`. An ambiguous or invalid selector blocks it. `profile` can name a reusable group, which also settles the ambiguity. Compatible checks are [grouped](#grouping-checks) unless the request sets `isolated`. `preview_verification` shows the selection, the groups and what is blocked or excluded before anything is recorded.

Proposed tests must exist. vt knows the selectors of configured profiles, the Go tests and the pytest functions and the methods of `Test` and `unittest.TestCase` classes in files that Git tracks or does not ignore. It reads the files and runs no test framework.

A request belongs to one commit and turns stale at the next one. Repeating a pending request returns the same one, and at most 50 can be pending for a commit. Restart the server after enabling a setting. Disabling it takes effect at once.

An agent that can run shell commands can also run `vt`. These settings do not restrict that: control it with the permissions of the agent.

## OSV-Scanner reports

Use `result_format = "osv-scanner"` to record whether a lockfile's dependencies meet a severity policy. vt reads [OSV-Scanner](https://github.com/google/osv-scanner)'s exit code and JSON report itself, so a broken scan is never mistaken for a policy violation. The selector is the lockfile's path relative to the project root, with forward slashes. Give each lockfile its own profile.

```toml
[security]
execution_mode = "local"
allow_network = true
minimum_severity = "high"

[profiles.web-dependencies]
selector = "web/package-lock.json"
command = ["osv-scanner", "scan", "source", "--all-packages", "--format", "json", "-L", "web/package-lock.json"]
result_format = "osv-scanner"
timeout_seconds = 300
```

| Scanner run | Result |
| --- | --- |
| Exit 0, no findings | `PASSED` |
| Exit 1, every finding below `minimum_severity` | `PASSED` |
| Exit 1, a finding at or above `minimum_severity` | `FAILED` |
| Any other exit, a report that is not JSON or exceeds 32 MiB, a report for another or more than one lockfile, no listed packages, a finding without advisory ID or GitHub severity, or an exit code that disagrees with the findings | `ERROR` |
| The profile timeout expires | `TIMEOUT` |

Severity is the GitHub advisory label in each record's `database_specific.severity`: `low`, `moderate`, `high` or `critical`. A finding without it gives `ERROR` rather than a level guessed from a CVSS score. `minimum_severity` applies to every `osv-scanner` profile, is part of the approved plan, and defaults to `low`, so any finding fails until you raise it. Keep `--all-packages`: without it a clean lockfile lists no packages, and vt cannot tell it from one the scanner did not read.

The evidence keeps the scan: the number of packages, every finding with package, installed version, advisory and severity, how many reach the threshold, or the reason the scan could not be judged, ending with the scanner's last diagnostic line after an error exit. `vt verify` prints it under the result, reports show it with the evidence and JSON reports carry it as `scan`. The evidence type defaults to `analysis`. See [dependency scanning](dependency-scanning.md) for online and offline advisories in a real project.

## Docker isolation

Set `execution_mode = "docker"` and `allow_network = false`. Add `image` to each profile using the complete local image ID from `docker image inspect --format '{{.Id}}' <name>`. Prepare a Linux image with the runner, dependencies, tar and /bin/sh. The runner receives a Git archive in /work. See [Docker prerequisites](architecture.md#docker-runner) and the [execution model](security.md).

## Evidence portability

[vt evidence export](cli/evidence-export.md) and [vt evidence import](cli/evidence-import.md) move signed evidence between CI jobs and machines of the same project. Trust is part of the committed configuration, so adding a signer goes through review like any other change.

```toml
[project]
name = "discount"
root = "."
id = "6f1c2a4e-8b3d-4c7a-9e21-5d0f3b8a7c64"

[evidence.trust]
match = "strict"

[evidence.trust.keys]
ci = "ed25519:9Lr0kPzQ4m8sV1n2c3x4b5v6n7m8q9w0e1r2t3y4u5i="
```

| Key | Behavior |
| --- | --- |
| `project.id` | Bundles from another identity are rejected. Add one to existing projects with any unique value, such as a UUID. |
| `evidence.trust.keys` | Named Ed25519 public keys from [vt evidence keygen](cli/evidence-keygen.md). Bundles signed by any other key, or unsigned, are rejected. The name is recorded on each imported record. |
| `evidence.trust.match` | `strict` (default) counts imported automated evidence as current only for the same commit, criterion, mapping, declared profile, platform and executable hash or Docker image. `portable` drops the platform and executable, so evidence from CI on Linux can count on a Windows or macOS workstation. |

Context never includes absolute paths, environment variables or database row IDs, so a fresh clone can match. Evidence that does not match stays in [vt history](cli/history.md) as historical. Local evidence is unaffected by `match` and still needs the full approved plan.

A CI job can verify and export, and a later job can import and evaluate:

```sh
# Job 1: verify and export. VT_EVIDENCE_SIGNING_KEY comes from a CI secret.
vt verify --all --dry-run --format json > plan.json
vt verify --all --approve "$(jq -r .approval plan.json)"
vt evidence export --output evidence.zip

# Job 2: same commit, fresh checkout.
vt init
vt requirements import --apply
vt evidence import evidence.zip
vt gate --policy release.toml
```
