# VeriTrellis

VeriTrellis (`vt`) is a local-first CLI that links software requirements to tests
and records which checks passed on a specific Git revision. It works with
projects developed by people or coding agents and keeps evidence in a local
SQLite database.

## What it does

- **Import requirements and scenarios** from OpenSpec, Spec Kit, Spec Kitty,
  Kiro, BMAD, ZeeSpec, SpecTorque output, generic Markdown, and VeriTrellis YAML.
- **Trace requirements to implementation** through explicit links to tasks,
  files, and test selectors.
- **Verify scenarios** with pytest, Go test output, or an authorized project
  command. Record manual reviews for criteria that need human assessment.
- **Assess changes and report results** by comparing Git revisions, selecting
  checks from explicit links, and reporting status, evidence, and regressions
  in Markdown or JSON.

## Build from source

Use the Go version declared in [`go.mod`](go.mod). From the repository root:

```sh
go install ./cmd/vt
vt --help
```

Add your Go binary directory to `PATH` if needed. The executable is named
`vt.exe` on Windows. The CLI runs without a separate SQLite server. Git is
required to compare revisions or record revision-bound evidence. Verification
profiles may require a project test runner or Docker.

## Quick start

Try the CLI from this repository's root. VeriTrellis uses its own OpenSpec
specifications as verification inputs.

```sh
vt init
vt scan
vt requirements import
vt requirements import --apply
vt requirement IMP-002
vt status
```

For your own project, configure specification paths and a mapping file in
`veritrellis.toml`. Map the test selector to the imported **criterion ID** and
configure a verification profile with the same selector. The
[implementation guide](docs/implementation-plan.md#verify-each-change-with-veritrellis)
walks through a complete example using this repository's test mappings and
profiles.

On a clean Git revision with a configured mapping and profile, preview the
command before approving the run. Replace the example IDs, profile name, and
approval digest with the values for your project.

```sh
vt verify --requirement REQ-001 --criterion SC-001 --profile example --dry-run
vt verify --requirement REQ-001 --criterion SC-001 --profile example --approve DIGEST_FROM_PREVIEW
vt report --format markdown
```

A mapping identifies the intended test. The approved run records the evidence.
An earlier result remains in history when its verification context changes.

## Coding agents

Install the shared project skill with `vt integrate --agent claude-code`,
`vt integrate --agent codex`, or `vt integrate --agent opencode`. The skill
guides agents through mapping tests, previewing plans, and reading evidence.
Codex and OpenCode can also use the read-only MCP server over stdio. See
[client configuration](docs/architecture.md#local-mcp-server).

## Documentation and development

- [Current specifications](openspec/specs/) define supported behavior.
- [Architecture and configuration](docs/architecture.md) describe import sources,
  test runners, and integrations.
- [Security and execution](docs/security.md) describe the approval and
  isolation model.
- [Roadmap](ROADMAP.md) covers the product design and planned work.

Run `go test ./...` and `go vet ./...` before submitting a change. Use
[OpenSpec changes](openspec/changes/) for changes to supported behavior and
follow the [implementation guide](docs/implementation-plan.md) to verify them
with `vt`.
