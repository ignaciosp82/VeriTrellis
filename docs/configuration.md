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
| `storage.database` | Project-relative SQLite path, default `.veritrellis/state.db`. Changing it selects another history. |
| `paths.specifications` | Project-relative source paths or supported patterns. OpenSpec discovery uses `openspec/specs/`. |
| `paths.importer` | Defaults to `auto`. See [supported formats and conventions](architecture.md#select-an-importer). |
| `paths.mappings` | List of [YAML mapping files](test-mappings.md). |
| `git.base_revision` | Default comparison ancestor. The first parent is used when unset. Regression gates require an explicit base. |
| `security.execution_mode`, `security.allow_network` | Explicitly choose trusted local execution with true or Docker with false. |

## Profiles

Each named profile has a selector matching a mapped test, an argument array and a timeout of 1–86400 seconds. Separate the executable and its arguments. Review the resolved command using [vt verify](cli/verify.md).

| result_format | Selector and command |
| --- | --- |
| `exit-code` (default) | A project-defined selector. Exit zero passes and a normal nonzero exit fails. |
| `go-test-json` | Use `package::TestName` and a matching `go test -json -count=1 -run ...` invocation. See [project profiles](../specs/verification.toml). |
| `pytest` | Use an exact node such as `tests/test_views.py::test_restore[compact]`. Set `command = ["python"]`. The interpreter must have pytest installed. |

## Docker isolation

Set `execution_mode = "docker"` and `allow_network = false`. Add `image` to each profile using the complete local image ID from `docker image inspect --format '{{.Id}}' <name>`. Prepare a Linux image with the runner, dependencies, tar and /bin/sh. The runner receives a Git archive in /work. See [Docker prerequisites](architecture.md#docker-runner) and the [execution model](security.md).
