# Link a scenario to a test

Use the [JavaScript example](../examples/downstream-js/) to trace a failing discount test to its requirement. Run `vt requirements import --apply` after reviewing the import. Find the scenario ID with `vt requirement DIS-001`.

## Connect the IDs

Add `mappings = ["test-mappings.yaml"]` under `[paths]` in [veritrellis.toml](configuration.md). Create the following YAML file in the project root.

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
```

The test selector must match the profile's `selector` exactly. The profile name selects the command. Here both are `negative-discount`. Task IDs refer to entries in the top-level tasks list. Tasks can also carry a source. Use project-relative paths for implementation files, without `*` or `?`. Names with brackets, such as `app/[id]/page.tsx`, are literal.

Requirement-level tests, tasks and files describe broader links. Put the test under the individual criterion to make it eligible for verification. File links help [changed selection](cli/verify.md) identify potential impact.

## Items without an ID

OpenSpec headings often have no ID. Name the requirement by its source file and heading, and the scenario by its heading. `vt requirement` shows both.

```yaml
requirements:
  - id: openspec/specs/auth/spec.md#Login
    criteria:
      - id: Valid password
        tests: [login]
```

Mapping files reject IDs such as `local:3`. That number belongs to one database, so in CI or in another clone it can name a different scenario. If you rename a heading, update its mapping. An ID in the heading, such as `AUTH-001 Login`, keeps the link.

## Find candidates

[`vt suggest`](cli/suggest.md) ranks existing tests for the criteria that have none, shows the diff of the mapping file and links a test when you approve it.

## Check the connection

Commit the files and inspect the plan.

```sh
vt requirement --format json DIS-001
vt verify --requirement DIS-001 --criterion DIS-001-01 --profile negative-discount --dry-run
```

Check the command and revision. Repeat the same selection with `--approve` and the printed digest in place of `--dry-run`. Use [status](cli/status.md) for current evidence and [history](cli/history.md) for previous attempts.

## Manual review

For an imported criterion requiring human judgment, use a separate entry without automated tests.

```yaml
requirements:
  - id: UI-001
    criteria:
      - id: UI-001-01
        manual: true
```

Record the observation with [vt evidence add-manual](cli/evidence.md).
