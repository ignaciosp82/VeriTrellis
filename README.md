# VeriTrellis

[![CI](https://github.com/ignaciosp82/VeriTrellis/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/ignaciosp82/VeriTrellis/actions/workflows/ci.yml)
[![GitHub Release](https://img.shields.io/github/v/release/ignaciosp82/VeriTrellis?logo=github)](https://github.com/ignaciosp82/VeriTrellis/releases/latest)
[![Go Version](https://img.shields.io/github/go-mod/go-version/ignaciosp82/VeriTrellis?logo=go)](https://go.dev/)
[![Downloads](https://img.shields.io/github/downloads/ignaciosp82/VeriTrellis/total)](https://github.com/ignaciosp82/VeriTrellis/releases)
![Platforms](https://img.shields.io/badge/platforms-Windows%20%7C%20macOS%20%7C%20Linux-blue)
![MCP](https://img.shields.io/badge/MCP-supported-8A2BE2)

**From requirements to verifiable evidence.**

VeriTrellis (`vt`) is a local-first CLI that links software requirements to tests
and records which checks passed on a specific Git revision. It works with
projects developed by people or coding agents and keeps evidence in a local
SQLite database.

[Getting Started](#install) · [Releases](https://github.com/ignaciosp82/VeriTrellis/releases) · [Roadmap](ROADMAP.md) · [Specifications](openspec/specs)

## What it does

- **Import requirements and scenarios** from OpenSpec, Spec Kit, Spec Kitty,
  Kiro, BMAD, ZeeSpec, SpecTorque output, generic Markdown, and VeriTrellis YAML.
- **Trace requirements to implementation** through explicit links to tasks,
  files, and test selectors.
- **Verify scenarios** with pytest, Go test output, or an authorized project
  command. Record manual reviews for criteria that need human assessment.
- **Assess changes and report results** by comparing Git revisions, selecting
  checks from explicit links, and reporting status, evidence, and regressions
  in Markdown, JSON, or standalone HTML.

## Install

Download the archive for your operating system and CPU from
[GitHub Releases](https://github.com/ignaciosp82/VeriTrellis/releases). Use
the accompanying `SHA256SUMS.txt` to verify the archive before extracting
`vt` or `vt.exe`. The archive contains one executable. Add its directory
to `PATH` or use its absolute path in your MCP client.

| Platform | x64 | ARM64 | Format |
| --- | --- | --- | --- |
| Windows | `windows_amd64` | `windows_arm64` | ZIP |
| macOS | `darwin_amd64` (Intel) | `darwin_arm64` (Apple Silicon) | tar.gz |
| Linux | `linux_amd64` | `linux_arm64` | tar.gz |

Verify the archive with `Get-FileHash -Algorithm SHA256 <archive>` in
PowerShell, `shasum -a 256 <archive>` on macOS, or
`sha256sum <archive>` on Linux. Compare the output with the line for that
filename in `SHA256SUMS.txt`. Run `vt --version` after extraction to see the
release and source commit.

### Build from source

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

For all configured automated checks, start with
`vt verify --all --dry-run` and use the batch digest with
`vt verify --all --approve DIGEST_FROM_PREVIEW`. The preview also lists
manual criteria and checks without runnable profiles.

A mapping identifies the intended test. The approved run records the evidence.
Use `vt history REQ-001` or `vt history --format json REQ-001` to see each
recorded check attempt and manual review in chronological order, including
retries on the same commit. Each entry shows its previous result for the same
check or manual criterion when one exists. Use `vt status` for the requirement's
current verification state.

Use `vt report --base <revision> --format html` to compare an ancestor with
the current clean revision. The evolution summary groups regressions,
recoveries, and evidence gaps by requirement. Available base and head outcomes
link to their evidence rows in Markdown and HTML. JSON includes the same
evidence IDs and fragments.

## Quality gates

Commit a policy such as [release.toml](examples/downstream-js/release.toml).
With a build from this branch, run the following in a clean checkout after
recording both revisions' evidence in the same project database.

```sh
vt gate --policy release.toml --base HEAD~1 --format json
```

Set either or both integer limits under `[quality_gates]`. The minimum verified
percentage (0–100) uses all imported requirements and compares before rounding.
Pending criteria or an empty scope make this metric unavailable.
`maximum_regressions` counts confirmed automated check regressions and requires
an explicit base. Missing or incomparable evidence makes that comparison
incomplete. A confirmed excess still fails the rule.

| Exit | Decision |
| --- | --- |
| 0 | PASSED, all rules satisfied or waived |
| 1 | FAILED, at least one confirmed unwaived violation |
| 2 | INDETERMINATE, required evidence or comparison base missing |
| 3 | Command error, such as invalid TOML or an invalid revision |

Omit `--format json` for text. Both formats show thresholds and observations.
Each rule allows one optional exception. Append a table like this to the policy.

```toml
[[exceptions]]
rule = "maximum_regressions"
owner = "release-team"
reason = "Known failure tracked in issue 123"
expires = 2026-01-01T00:00:00Z
```

This example has expired. Before expiry, a violation retains its failed result
with `waived=true`. Evidence gaps still prevent approval. Review policy changes
in CI alongside the code. The gate reads existing evidence without running tests.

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
- [JavaScript CI example](examples/downstream-js/) shows how to verify scenarios in another repository using a pinned release and GitHub Actions.
- [HTTP contract pilot](examples/http-contract/) maps an OpenAPI response test to a scenario and detects a missing-field regression between revisions.

Run `go test ./...` and `go vet ./...` before submitting a change. Use
[OpenSpec changes](openspec/changes/) for changes to supported behavior and
follow the [implementation guide](docs/implementation-plan.md) to verify them
with `vt`.
