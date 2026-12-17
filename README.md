# VeriTrellis

[![CI](https://github.com/ignaciosp82/VeriTrellis/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/ignaciosp82/VeriTrellis/actions/workflows/ci.yml)
[![GitHub Release](https://img.shields.io/github/v/release/ignaciosp82/VeriTrellis?logo=github)](https://github.com/ignaciosp82/VeriTrellis/releases/latest)
[![Go Version](https://img.shields.io/github/go-mod/go-version/ignaciosp82/VeriTrellis?logo=go)](https://go.dev/)
[![Downloads](https://img.shields.io/github/downloads/ignaciosp82/VeriTrellis/total)](https://github.com/ignaciosp82/VeriTrellis/releases)
![Platforms](https://img.shields.io/badge/platforms-Windows%20%7C%20macOS%20%7C%20Linux-blue)
![MCP](https://img.shields.io/badge/MCP-supported-8A2BE2)
[![License: Apache 2.0](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](LICENSE)
[![M8ven Score](https://m8ven.ai/badge/mcp/ignaciosp82-veritrellis-k8f3pg?v=78e019d6c926920c6ea8eb3d5b9455a0)](https://m8ven.ai/mcp/ignaciosp82-veritrellis-k8f3pg?s=readme)
[![Verification status](https://img.shields.io/endpoint?url=https%3A%2F%2Fignaciosp82.github.io%2FVeriTrellis%2Fbadges%2Fverification.json&style=flat)][vt-report]
[![Verified requirements](https://img.shields.io/endpoint?url=https%3A%2F%2Fignaciosp82.github.io%2FVeriTrellis%2Fbadges%2Frequirements.json&style=flat)][vt-report]
[![Verified acceptance criteria](https://img.shields.io/endpoint?url=https%3A%2F%2Fignaciosp82.github.io%2FVeriTrellis%2Fbadges%2Fcriteria.json&style=flat)][vt-report]
[![Criteria with direct tests](https://img.shields.io/endpoint?url=https%3A%2F%2Fignaciosp82.github.io%2FVeriTrellis%2Fbadges%2Fdirect-tests.json&style=flat)][vt-report]
[![Confirmed regressions](https://img.shields.io/endpoint?url=https%3A%2F%2Fignaciosp82.github.io%2FVeriTrellis%2Fbadges%2Fregressions.json&style=flat)][vt-report]
[![Quality gate decision](https://img.shields.io/endpoint?url=https%3A%2F%2Fignaciosp82.github.io%2FVeriTrellis%2Fbadges%2Fgate.json&style=flat)][vt-report]

Live self-verification of `main`, published by CI · [Latest report][vt-report] · [How to read and generate these badges](docs/cli/badges.md)

[vt-report]: https://ignaciosp82.github.io/VeriTrellis/report.html

**From requirements to verifiable evidence.**

VeriTrellis (`vt`) is a local-first CLI that links software requirements to tests
and records which checks passed on a specific Git revision. It works with
projects developed by people or coding agents and keeps evidence in a local
SQLite database.

[Website](https://ignaciosp82.github.io/VeriTrellis/) · [Getting Started](#install) · [Releases](https://github.com/ignaciosp82/VeriTrellis/releases) · [Roadmap](ROADMAP.md) · [Specifications](openspec/specs)

## Reading the verification badges

The verification badges show the latest successful self-verification of `main`.
After each push, CI verifies the commit against its parent, then publishes the
badge JSON and the HTML report to GitHub Pages. The README reads them through
Shields.io, so it never needs a commit to stay current. A failed run publishes
nothing and the previous snapshot stays online. Shields.io and GitHub cache the
images, so a new result can take a few minutes to appear.

Each `vt-self-verification` artifact also contains the badges for its run. To
generate a set for your own verified checkout, run
`vt badges --base HEAD^ --output ../badges`. Add `--policy <file>` for the
[quality gate](specs/badge-policy.toml) and `--report-url <url>` to link each
image to the report.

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

To run a check, [map a criterion to a test](docs/test-mappings.md) and commit the configuration. On a clean revision, run `vt verify --all --dry-run`. Review the commands and use the printed digest with `vt verify --all --approve DIGEST_FROM_PREVIEW`. Inspect the results with `vt status`.

## CLI reference

Use `vt --help` to check your installed version against the [command index](docs/cli/README.md).

| Command | Description |
| --- | --- |
| [`vt init`](docs/cli/init.md) | Initialize local configuration and SQLite storage. |
| [`vt scan`](docs/cli/scan.md) | Discover importable specifications without saving requirements. |
| [`vt requirements import`](docs/cli/requirements-import.md) | Preview or apply requirement and criterion changes. |
| [`vt requirement`](docs/cli/requirement.md) | Inspect source, criteria, task links, files, tests and evidence. |
| [`vt status`](docs/cli/status.md) | Summarize verification coverage for the current revision. |
| [`vt verify`](docs/cli/verify.md) | Preview and approve automated checks. |
| [`vt evidence add-manual`](docs/cli/evidence.md) | Record a human review for a manual criterion. |
| [`vt history`](docs/cli/history.md) | Read chronological attempts and reviews, including retries. |
| [`vt diff`](docs/cli/diff.md) | Compare revisions and identify affected checks and regressions. |
| [`vt report`](docs/cli/report.md) | Export states, evidence and revision comparisons. |
| [`vt badges`](docs/cli/badges.md) | Generate SVG, Shields JSON and Markdown from verification results. |
| [`vt gate`](docs/cli/gate.md) | Evaluate quality policies against recorded evidence. |
| [`vt integrate`](docs/cli/integrate.md) | Install the project skill for a coding agent. |
| [`vt mcp serve`](docs/cli/mcp.md) | Serve read-only project queries over MCP stdio. |

## Coding agents

Install the shared project skill with `vt integrate --agent claude-code`,
`vt integrate --agent codex`, or `vt integrate --agent opencode`. The skill
guides agents through mapping tests, previewing plans, and reading evidence.
Codex and OpenCode can also use the read-only MCP server over stdio. See
[client configuration](docs/architecture.md#local-mcp-server).

## Documentation

- [Configuration](docs/configuration.md) covers project settings, profiles and isolation.
- [Test mappings](docs/test-mappings.md) connects scenarios, files, tasks and tests.
- [Quality gates](docs/quality-gates.md) explains thresholds and exceptions in CI.
- [Troubleshooting](docs/troubleshooting.md) covers common diagnostics.
- [Style guide](docs/style-guide.md) defines the logo, colors and typography for the website and HTML report.

- [Current specifications](openspec/specs/) define supported behavior.
- [Architecture and configuration](docs/architecture.md) describe import sources,
  test runners, and integrations.
- [Security and execution](docs/security.md) describe the approval and
  isolation model.
- [Roadmap](ROADMAP.md) covers the product design and planned work.
- [JavaScript CI example](examples/downstream-js/) shows how to verify scenarios in another repository using a pinned release and GitHub Actions.
- [HTTP contract pilot](examples/http-contract/) maps an OpenAPI response test to a scenario and detects a missing-field regression between revisions.

## Development

Run `go test ./...` and `go vet ./...` before submitting a change. Use
[OpenSpec changes](openspec/changes/) for changes to supported behavior and
follow the [implementation guide](docs/implementation-plan.md) to verify them
with `vt`.

## License

VeriTrellis is licensed under the [Apache License, Version 2.0](LICENSE).
Native release archives include `LICENSE` and `THIRD_PARTY_NOTICES.txt` with
the terms and notices for Go and the dependencies used by that build.
