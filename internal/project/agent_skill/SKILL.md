---
name: veritrellis
description: Use vt (VeriTrellis) to trace requirements and acceptance criteria to tests, check what a change affects, run approved verification and report revision-bound evidence. Use it when implementing, testing or reviewing work against a specification, or when setting up vt, CI gates, badges or evidence bundles.
---

# Verify requirements with VeriTrellis

`vt` links imported requirements and their criteria to tests, runs approved checks and records evidence for the exact Git revision. Run every command from the project root. Prefer `--format json` when you parse output.

## Rules

- Never pass `--approve` until the person has seen the preview: the selected criteria, commands, tests that share a launch, execution mode and timeouts. Approve only the digest of the plan they accepted. The same applies to `vt requests --id <id> --approve <digest>`. If anything changes, preview again.
- Verification needs a clean Git revision. Commit pending work following the project's workflow first, or report the blocker. Write generated files (reports, badges, bundles) outside the checkout.
- A mapping, a preview, or a blocked, excluded or unavailable check is pending evidence. Report only recorded results as verified.
- Never record a manual review on your own judgment. Prepare `vt evidence add-manual` for the person and run it only with their decision, observations and name. A draft sent with `propose_manual_evidence` is theirs to confirm.
- Never read, print or commit a private signing key.
- If the project has no `veritrellis.toml`, read [setup](references/setup.md) first.

## Implement or test a criterion

1. Inspect the requirement: `vt requirement --format json <requirement-id>`. Find the exact criterion ID and the behavior it specifies. If the specification changed, preview `vt requirements import`, check removals (`retire`, `retire-criteria`) and apply with `vt requirements import --apply`.
2. Write or find a test that asserts that behavior. `vt suggest --requirement <id> --criterion <id> --format json` ranks existing tests by shared words: read a candidate before you rely on it, and let the person approve or dismiss it. In a YAML file listed under `[paths].mappings`, add its selector to the criterion's `tests`. Keep existing links. A requirement-level test is only a reference: coverage needs a criterion-level link. Add implementation files under `files` so changed selection can find them.

   ```yaml
   requirements:
     - id: REQ-042
       criteria:
         - id: SC-042-01
           tests:
             - "example.com/app/internal/auth::TestExpiredTokenIsRejected"
           files: [internal/auth/token.go]
   ```

3. If a `[reusable_profiles.<name>]` group in `veritrellis.toml` has a `match_prefix` that covers the test, add no profile: the mapping is enough. Otherwise reuse a profile whose `selector` matches exactly, or add one for the project's runner. When several groups match, vt blocks the selector as ambiguous: name the group with `--profile`, and never guess for a batch. See [runners](references/runners.md) for each result format and per-tool commands.

   ```toml
   [profiles.expired-token]
   selector = "example.com/app/internal/auth::TestExpiredTokenIsRejected"
   command = ["go", "test", "-json", "-count=1", "-run", "^TestExpiredTokenIsRejected$", "./internal/auth"]
   result_format = "go-test-json"
   timeout_seconds = 60
   ```

4. Commit, then preview: `vt verify --requirement <id> --criterion <id> --profile <name> --dry-run --format json`. Present the plan and, once approved, run the same selection with `--approve <digest>` in place of `--dry-run --format json`.
5. Report with `vt status --format json` or `vt requirement --format json <id>`: evidence IDs, outcome and anything still pending.

A criterion that needs human judgment is mapped with `manual: true` and no tests. Ask the person to review it and record the result with `vt evidence add-manual --requirement <id> --criterion <id> --author <name> --result passed|failed --description <text>`.

## Check what a change affects

- `vt diff --base <revision> --format json` compares the head with an ancestor: affected checks, regressions, removed requirements and changed files with unknown impact.
- `vt verify --changed --base <revision> --dry-run --format json` selects checks linked to changed files. With an `[impact].graph`, it also selects checks inferred through dependencies and shows the path. `--explicit-only` skips inferred checks.
- Files with unknown impact (`not_in_graph`, `no_linked_dependents`) are not unaffected. Say so, and offer `vt verify --all` or new links.
- `vt verify --all --dry-run --format json` previews every configured check. Review blocked and excluded entries before approving. Checks with the same `group` run in one process and keep separate results. Preview with `--isolated` if one of them may depend on shared state.

## Investigate failures

- `vt status --format json` lists the current state of every requirement. A failed JUnit case shows `failure_kind`: `failure` for an assertion, `error` for a crash or broken fixture.
- `vt history --format json <requirement-id>` lists every attempt and review, including retries.
- `vt history doctor --security --format json` reports local observations. Never treat unknown or unsupported controls as passed.
- `vt history status --format json` reports partial runs. Use `vt history stats --format json` for storage accounting. Treat unknown pending counts as unknown, even when there are no partial runs.
- `vt history --flaky --format json` flags checks that both passed and failed on the same revision and execution context (`FLAKY`, or `UNCONFIRMED` below `quality.minimum_attempts`). Timeouts and errors are listed apart. Report a flaky check as unreliable evidence; do not retry until it passes or disable the test.
- `vt history --trend --format json` shows verification across recent revisions and marks regressions, recoveries and gaps.

## More

- [Setup](references/setup.md): `vt init`, `vt scan`, importers, configuration, Docker isolation and the dependency graph.
- [Runners](references/runners.md): profiles for Go, pytest, exit codes and JUnit XML tools.
- [Release](references/release.md): `vt gate`, `vt release verify`, `vt badges`, `vt report`, signed evidence bundles and CI.
- [MCP](references/mcp.md): queries, and requests or proposals when enabled, for the connected vt MCP server.

`vt integrate --check` reports whether this skill matches the installed vt. `vt integrate` updates an unedited copy.
