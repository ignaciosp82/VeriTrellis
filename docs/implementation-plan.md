# Implementation plan

1. Implement project initialization and its acceptance test.
2. Verify an OpenSpec scenario end to end using an authorized test profile.
3. Add the remaining importers, runner coverage and manual evidence.
4. Compare Git revisions and detect regressions.
5. Generate reports and verify this repository in CI.
6. Publish and test native binaries for Windows, macOS and Linux.

Acceptance behavior lives in `openspec/specs/`. MCP integration follows 0.1.0.

## Verify each change with VeriTrellis

GitHub Actions runs `python scripts/self_verify.py --report <path>` on Linux.
The command requires Go, Git, Python 3.11 or later, pytest, and the dependencies
in `examples/http-contract/requirements.txt`. It creates a
temporary Git snapshot, uses `vt verify --all` to approve and execute checks with configured
profiles, and verifies that the final report contains current passing evidence.
Each verification job publishes selected outcomes and exclusions in the
GitHub Actions summary and retains JSON, standalone HTML and exclusions
as artifacts. Missing or nonpassing current evidence keeps the job failed.

The separate Docker job runs `EXE-006-01`, the container case of
`EXE-008-04` and the grouped checks of `EXE-013-05` with `python scripts/self_verify.py --docker --report <path>`.
The helper loads the digest-pinned image if needed and configures the
profiles with its local image ID. The approved `vt` plan runs without
network access or host mounts. The `junit-xml` profiles write their reports
through `{report_dir}` inside the container, and the helper fails if a
report reaches the worktree. CI retains the JSON report and requires
current passing evidence.

After implementing an OpenSpec change, build the current `vt` binary and
exercise the affected behavior in an isolated copy of the project inputs.
For changes that touch requirement discovery or storage, initialize the
copy, scan the current specs, preview the import, apply it, and verify that
an identical reimport reports the same requirements as unchanged.

To check the project's first test mapping, copy `verification/test-mappings.yaml`
into the isolated project and add this to its `veritrellis.toml`:

```toml
[paths]
mappings = ["verification/test-mappings.yaml"]
```

Run `vt requirement IMP-002` and confirm that `IMP-002-01` links to
`veritrellis/cmd/vt::TestImportOpenSpecProject`.

For the execution check, work in a disposable Git copy of the source and use
`verification/verification.toml` as its root `veritrellis.toml`. Commit the fixture,
initialize it, and import the requirements. Preview the check with
`vt verify --requirement IMP-002 --criterion IMP-002-01 --profile import-scenario --dry-run`.
Review the command and rerun it with `--approve <digest>` in place of
`--dry-run`. Inspect the historical result with `vt requirement IMP-002`.
Confirm `vt status --format json` reports `IMP-002-01` as verified and
`IMP-002` as partially verified. Create another commit and confirm the earlier
outcome becomes historical while the criterion returns to pending.

The approved verification test now inspects the stored result for
`EVD-005-01` automatically. To exercise manual verification, use a separate
[manual criterion](test-mappings.md#manual-review) in a disposable project.
Confirm that the review returns to pending on another revision.

The [self-verification inventory](../verification/coverage-gaps.json) lists criteria
still pending in the main job. Remove an entry when its test is linked and
passes. Inspect the complete report as well as the selected checks.

For generic Markdown, copy `DESIGN.md` into the disposable Git project
and add it to `[paths].specifications`. Verify that `vt scan` lists its
`CA-xxx` headings, and that `vt requirement CA-002` points to the original
heading after import. Use the `import-markdown` profile for `IMP-002-02`
to verify that marked examples are excluded.

For native YAML, copy `examples/requirements.vt.yaml` into the disposable Git
project and add it to `[paths].specifications`. Scan, import and inspect
`REQ-PREFERENCES`. Use the `import-native` profile for `IMP-008-01` and
`IMP-008-02` to verify accepted input and rejection of an unsupported version.

Record which checks the current binary can perform. As criterion mappings
and authorized execution become available, use `vt` to run mapped tests and
record evidence for the revision under test. Keep Go tests and OpenSpec
validation alongside these checks. A successful import establishes
traceability, while a verification run is required to establish conformity.
