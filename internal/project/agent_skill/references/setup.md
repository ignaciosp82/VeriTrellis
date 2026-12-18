# Set up VeriTrellis in a project

Read this when the project has no `veritrellis.toml`, or when you change sources, profiles, isolation or impact analysis. Propose configuration changes to the person and commit them with the project's workflow.

## Initialize and import

1. `vt init` writes `veritrellis.toml` with a stable `project.id` and creates the SQLite database (default `.veritrellis/state.db`). Keep the database out of version control, for example in `.gitignore`.
2. `vt scan` counts importable requirements without saving them. If the count is zero or the wrong format is detected, set the importer and source paths.
3. `vt requirements import` previews additions, changes and removals. Check `retire` and `retire-criteria` entries: applying an empty scan retires everything. Apply with `vt requirements import --apply`.

```toml
[paths]
importer = "openspec"
specifications = ["openspec/specs/**/spec.md"]
mappings = ["test-mappings.yaml"]
```

`importer` accepts `auto` (default), `openspec`, `markdown`, `native`, `spec-kit`, `spec-kitty`, `kiro`, `bmad`, `zeespec` and `spectorque`. Spec Kitty also accepts Spec Kit documents, so set `importer = "spec-kitty"` with explicit `specifications` when the project uses Spec Kitty. For generic Markdown, use headings such as `## REQ-001: Save preferences` and identified bullets such as `- AC-001: Preserve the choice`.

## Mappings

Mapping files list requirements, their criteria and the tests, tasks and files linked to each criterion. Only criterion-level tests count as coverage. Use project-relative paths.

```yaml
tasks:
  - id: DISCOUNT-CHECK
    title: Validate discount amounts
    files: [discount.mjs]
requirements:
  - id: DIS-001
    criteria:
      - id: DIS-001-01
        tasks: [DISCOUNT-CHECK]
        files: [discount.mjs]
        tests: [negative-discount]
      - id: DIS-001-02
        manual: true
```

## Execution policy

Choose the execution mode explicitly under `[security]`:

- Trusted local process: `execution_mode = "local"` and `allow_network = true`. Commands run on this machine with network access.
- Docker isolation: `execution_mode = "docker"` and `allow_network = false`. Add `image` to each profile with the full local image ID from `docker image inspect --format '{{.Id}}' <name>`. The image needs the runner, its dependencies, `tar` and `/bin/sh`. The command receives a Git archive of the commit in `/work`, without network or host mounts.

Ask the person which mode to use. Do not switch a project from Docker to local execution on your own.

## Dependency graph

Explicit `files` links cover only the files you map. A committed dependency graph lets `vt diff`, `vt verify --changed`, `vt report` and MCP infer criteria affected through shared code.

```toml
[impact]
graph = "dependencies.json"
```

```json
{
  "version": 1,
  "modules": {
    "money": { "paths": ["src/money.mjs"] },
    "cart": { "paths": ["src/cart.mjs"], "depends_on": ["money"] }
  }
}
```

Generate it with the project's own tools, such as `go list -deps -json`, madge `--json` or pydeps, and commit it. A changed file outside every module stays unknown as `not_in_graph`.

## Other settings

- `git.base_revision` sets the default comparison ancestor. Regression gates still need an explicit `--base`.
- `evidence.trust` configures which signed bundles may be imported. See [release](release.md).
