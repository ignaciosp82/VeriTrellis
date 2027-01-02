<p align="center"><img src="site/logo.svg" alt="VeriTrellis logo" width="96"></p>

# VeriTrellis

[![CI](https://github.com/ignaciosp82/VeriTrellis/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/ignaciosp82/VeriTrellis/actions/workflows/ci.yml)
[![GitHub Release](https://img.shields.io/github/v/release/ignaciosp82/VeriTrellis?logo=github)](https://github.com/ignaciosp82/VeriTrellis/releases/latest)
[![Go Version](https://img.shields.io/github/go-mod/go-version/ignaciosp82/VeriTrellis?logo=go)](https://go.dev/)
![Platforms](https://img.shields.io/badge/platforms-Windows%20%7C%20macOS%20%7C%20Linux-blue)
![MCP](https://img.shields.io/badge/MCP-supported-8A2BE2)
[![License: Apache 2.0](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](LICENSE)
[![Downloads](https://img.shields.io/github/downloads/ignaciosp82/VeriTrellis/total)](https://github.com/ignaciosp82/VeriTrellis/releases)
[![M8ven Score](https://m8ven.ai/badge/mcp/ignaciosp82-veritrellis-k8f3pg?v=78e019d6c926920c6ea8eb3d5b9455a0)](https://m8ven.ai/mcp/ignaciosp82-veritrellis-k8f3pg?s=readme)

**From requirements to verifiable evidence.**

VeriTrellis (`vt`) is a local-first CLI that links software requirements to tests
and records which checks passed on a specific Git revision. It works with
projects developed by people or coding agents and keeps evidence in a local
SQLite database. It answers one question: can we demonstrate that the software
meets its specification?

[Website](https://ignaciosp82.github.io/VeriTrellis/) · [Español](https://ignaciosp82.github.io/VeriTrellis/es/) · [Releases](https://github.com/ignaciosp82/VeriTrellis/releases) · [CLI reference](docs/cli/README.md) · [Roadmap](ROADMAP.md) · [Specifications](openspec/specs)

## What it does

- **Import requirements** from OpenSpec, Spec Kit, Spec Kitty, Kiro, BMAD,
  ZeeSpec, SpecTorque output, generic Markdown and VeriTrellis YAML.
- **Trace to implementation** with explicit links from each acceptance
  criterion to tasks, files and test selectors.
- **Verify scenarios** with JUnit XML from almost any test tool, pytest, Go
  test JSON or any project command, after
  you preview and approve the exact plan. Record manual reviews where a human
  must decide.
- **Find missing links** with ranked suggestions of existing tests for criteria
  without tests. They are computed locally, and you approve each one.
- **Catch regressions** by comparing Git revisions and running only the checks
  a change affects.
- **Gate your CI** with quality policies and publish the result as badges.
- **Share evidence** between CI jobs and machines as signed bundles that are
  checked against the project's trusted keys before import.
- **Work with coding agents** through a project skill for Claude Code, Codex,
  OpenCode, GitHub Copilot, Cursor, Gemini CLI, Kiro and other agents that read
  Agent Skills, and an MCP server that is read-only by default.

## Core concepts

| Term | Meaning |
| --- | --- |
| Requirement | An imported specification item, such as an OpenSpec requirement. |
| Criterion | An acceptance criterion or scenario of a requirement. Evidence is recorded per criterion. |
| Mapping | A YAML entry that links a criterion to tasks, files and tests. |
| Profile | A named command in `veritrellis.toml` that runs a mapped test. |
| Evidence | A recorded test result or manual review, bound to a Git revision and an execution fingerprint. |
| State | `VERIFIED`, `PARTIALLY_VERIFIED`, `FAILED`, `PENDING` or `NEEDS_REVIEW` for the current revision. |

Evidence from an older revision stays in the history but does not verify the
current one. Reimporting keeps identities stable. Removed items are retired,
not deleted, and their identities come back if they reappear.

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

Try this in a fresh clone, from the Git worktree root. VeriTrellis uses its
own OpenSpec specifications as verification inputs.

```sh
vt init                          # create veritrellis.toml and the local database
vt scan                          # discover specifications
vt requirements import           # preview the import
vt requirements import --apply
vt requirement IMP-002           # inspect one requirement
vt status                        # summarize coverage for this revision
```

A new `veritrellis.toml` is untracked. Until you commit or ignore it, `vt status`
reports an unavailable verification context. The generated configuration
does not enable the repository's [self-verification](docs/self-verification.md)
profiles. Keep the local `.veritrellis/` database out of Git.

### Run a verification

For a working example, copy the contents of [downstream-js](examples/downstream-js/)
into a separate directory outside this repository. Use Node.js 22 or later.
Initialize Git there, commit the example files and run `vt init` followed by
`vt requirements import --apply`. The example already maps the discount
criterion to a test in a YAML file listed under `paths.mappings`. To also
link the implementation file in your own project, add a `files` entry.

```yaml
requirements:
  - id: DIS-001
    criteria:
      - id: DIS-001-01
        files: [discount.mjs]
        tests: [negative-discount]
```

The example includes a matching `negative-discount` profile. Commit any
edits and review the local command before approving. Replace
`DIGEST_FROM_PREVIEW` with the printed approval digest.

```sh
vt verify --all --dry-run                      # review commands and get a digest
vt verify --all --approve DIGEST_FROM_PREVIEW  # run exactly that plan
vt status
vt report --format html > ../verification.html
```

See [test mappings](docs/test-mappings.md) and [profiles](docs/configuration.md#profiles).

## How verification works

1. **Preview.** `vt verify --all --dry-run` resolves each mapped criterion to a
   profile and prints the commands, timeouts and execution environment, with a
   digest.
2. **Approve.** `--approve <digest>` runs only that exact plan. If the plan
   changes, the digest is stale and a new preview is needed.
3. **Execute.** Commands run on a clean worktree, as argument arrays with a
   filtered environment and a timeout. Choose trusted local execution or
   [Docker isolation](docs/architecture.md#docker-runner): offline, read-only,
   unprivileged, with CPU, memory and PID limits.
4. **Record.** Results are normalized and stored as evidence for that revision.

| Runner (`result_format`) | Use |
| --- | --- |
| `exit-code` | Any command. Exit zero passes. |
| `go-test-json` | One Go test from `go test -json`. |
| `pytest` | One pytest node ID. |
| `junit-xml` | One test case from a JUnit XML report: Jest, Vitest, Node, gotestsum, Maven, Gradle, pytest and more. See [JUnit XML reports](docs/configuration.md#junit-xml-reports). |
| `mutation-json` | Mutation score of a file or directory from a Stryker-compatible JSON report, passing at `mutation.minimum_score`. See [Mutation reports](docs/configuration.md#mutation-reports). |
| `govulncheck` | Check a Go module for calls to vulnerable symbols. See [Go dependency scans](docs/dependency-scanning.md#go-modules-with-govulncheck). |
| `osv-scanner` | One lockfile scanned by OSV-Scanner, failing at `security.minimum_severity`. See [OSV-Scanner reports](docs/configuration.md#osv-scanner-reports). |

One [reusable profile](docs/configuration.md#reusable-profiles) can run every Go,
pytest or JUnit XML test under a prefix, so a new test needs only its mapping. It
can also [group](docs/configuration.md#grouping-checks) the checks of a package,
file or command in one process and still record each result on its own.
`vt profiles discover` proposes these profiles and `vt profiles migrate` moves
repeated ones into them.

Criteria that need human judgment are marked `manual: true` and recorded with
`vt evidence add-manual`. See [security and execution](docs/security.md).

## Use in CI

- `vt verify --changed --base HEAD~1 --dry-run` selects only the checks linked to
  changed files. Unlinked files can have unknown impact. With a
  [dependency graph](docs/configuration.md#dependency-graph) it also selects
  checks reached through dependencies and explains each path.
- `vt diff --base HEAD~1` lists affected checks, regressions and removed
  requirements between revisions.
- [v0.13.0 upgrade notes](docs/releases/v0.13.0.md) cover approval changes and SQLite compatibility. On the development branch, `vt history doctor --security` reports local security checks. Inspect each control even when the command succeeds.
- `vt history status` identifies incomplete runs. Use `vt history stats` to see how much space shared definitions and compressed facts save.
- `vt history --trend --limit 10` shows verified requirements over the total
  for each of the last commits, with regressions, recoveries, gaps and scope
  changes.
- `vt history --flaky` flags checks that both passed and failed on the same
  commit and execution context, with the evidence behind each flag. Timeouts
  are listed apart and never count as failures.
- `vt badges --output ../badges` writes SVG, Shields JSON and Markdown from the results.

The [JavaScript CI example](examples/downstream-js/) verifies another
repository with a pinned release and GitHub Actions.

### Quality gates

`vt gate --policy release.toml --base HEAD~1` evaluates a minimum verified
percentage and a maximum number of confirmed regressions. Each rule can carry
one time-limited exception with an owner and a reason.

| Exit | Decision |
| --- | --- |
| 0 | Passed |
| 1 | Failed |
| 2 | Indeterminate: evidence or comparison base missing |
| 3 | Command error |

See [quality gates](docs/quality-gates.md).

`vt release verify --base v0.11.0 --target v0.11.1-rc.1` evaluates the
candidate against the previous release using recorded evidence. It lists
verified additions and revised criteria separately from regression gaps.
Missing required evidence keeps the decision `INCOMPLETE`.
See [vt release verify](docs/cli/release-verify.md) and the
[assessment for v0.11.1](https://github.com/ignaciosp82/VeriTrellis/actions/runs/51976990664).

### Share evidence between jobs

`vt evidence export --output ../run.zip` writes the evidence of a commit as a
bundle signed with a key from `vt evidence keygen`. Another job or machine runs
`vt evidence import ../run.zip`, which accepts only the same `project.id` and
signers listed under `evidence.trust.keys`, and adds nothing on reimport.
Imported results count as current only when their execution context matches,
strictly by default or across platforms with `match = "portable"`. See
[evidence portability](docs/configuration.md#evidence-portability).

## Reports

`vt report` exports Markdown, JSON or a standalone HTML dashboard. The
dashboard works offline: search criteria, files and tests, filter by pending
action, export CSV or JSON, and follow each claim to its evidence. Evidence is
classified by type, origin, method and freshness. Add `--trend 10` to chart
verification over recent revisions, with gaps, regressions and recoveries. See the
[live report of this repository][vt-report] and [vt report](docs/cli/report.md).

## Coding agents and MCP

`vt integrate` installs a project skill in `.agents/skills`, the shared
[Agent Skills](https://agentskills.io) location read by Codex, OpenCode,
GitHub Copilot, Cursor, Gemini CLI, Windsurf, Amp, Goose, Cline, Junie, Pi and
others. Add `--agent claude-code`, `thinkrail`, `kiro`, `continue` or `trae` for
agents with their own directory. The skill guides agents through mapping tests
to criteria, previewing and approving verification, checking what a change
affects and investigating failures, with references for setup, runners,
releases and MCP. Rerun `vt integrate` after upgrading vt to update an unedited
copy, and use `vt integrate --check` in CI. See
[vt integrate](docs/cli/integrate.md).

`vt mcp serve --project <path>` exposes the project to MCP clients over stdio.
By default its tools are read-only: `get_project_status`, `list_requirements`,
`get_requirement_details`, `get_requirement_coverage`,
`list_failed_verifications`, `get_affected_requirements`,
`get_latest_evidence`, `get_verification_trend` and `get_flaky_checks`. Running checks and recording evidence stay in the CLI.
With [separate permissions](docs/configuration.md#agent-requests), agents can also
ask for a verification run, propose test links or draft a manual review. A person
decides each one with [`vt requests`](docs/cli/requests.md).

Most clients, including Claude Code and Claude Desktop, accept this entry.
Keep `--project` with an absolute path, because clients often start servers
from another directory.

```json
{
  "mcpServers": {
    "veritrellis": {
      "command": "vt",
      "args": ["mcp", "serve", "--project", "/absolute/path/to/project"]
    }
  }
}
```

The server makes no network requests and collects no data. See
[client configuration](docs/architecture.md#local-mcp-server) and the
[privacy policy](PRIVACY.md).

## Verified by itself

[![Verification status](https://img.shields.io/endpoint?url=https%3A%2F%2Fignaciosp82.github.io%2FVeriTrellis%2Fbadges%2Fverification.json&style=flat)][vt-report]
[![Verified requirements](https://img.shields.io/endpoint?url=https%3A%2F%2Fignaciosp82.github.io%2FVeriTrellis%2Fbadges%2Frequirements.json&style=flat)][vt-report]
[![Verified acceptance criteria](https://img.shields.io/endpoint?url=https%3A%2F%2Fignaciosp82.github.io%2FVeriTrellis%2Fbadges%2Fcriteria.json&style=flat)][vt-report]
[![Criteria with direct tests](https://img.shields.io/endpoint?url=https%3A%2F%2Fignaciosp82.github.io%2FVeriTrellis%2Fbadges%2Fdirect-tests.json&style=flat)][vt-report]
[![Confirmed regressions](https://img.shields.io/endpoint?url=https%3A%2F%2Fignaciosp82.github.io%2FVeriTrellis%2Fbadges%2Fregressions.json&style=flat)][vt-report]
[![Quality gate decision](https://img.shields.io/endpoint?url=https%3A%2F%2Fignaciosp82.github.io%2FVeriTrellis%2Fbadges%2Fgate.json&style=flat)][vt-report]
[![Dependency security](https://img.shields.io/endpoint?url=https%3A%2F%2Fignaciosp82.github.io%2FVeriTrellis%2Fbadges%2Fsecurity.json&style=flat)][vt-report]

The security badge reflects the last published scan of VeriTrellis against the public Go vulnerability database.

Every push to `main` is verified with `vt` against its parent commit. CI
publishes the badge JSON and the [HTML report][vt-report] to GitHub Pages, and
the README reads them through Shields.io. A failed run publishes nothing and
the previous snapshot stays online. Shields.io and GitHub cache the images, so
a new result can take a few minutes to appear.

Each `vt-self-verification` artifact also contains the badges for its run. To
generate a set for your own verified checkout, run
`vt badges --base HEAD^ --output ../badges`. Add `--policy <file>` for the
[quality gate](verification/badge-policy.toml) and `--report-url <url>` to link each
image to the report. See [self-verification](docs/self-verification.md) and
[vt badges](docs/cli/badges.md).

[vt-report]: https://ignaciosp82.github.io/VeriTrellis/report.html

## CLI reference

Use `vt --help` to check your installed version against the [command index](docs/cli/README.md). See [stability and compatibility](docs/stability.md) for which commands, flags, exit codes and JSON fields scripts can rely on.

| Command | Description |
| --- | --- |
| [`vt init`](docs/cli/init.md) | Initialize local configuration and SQLite storage. |
| [`vt scan`](docs/cli/scan.md) | Discover importable specifications without saving requirements. |
| [`vt requirements import`](docs/cli/requirements-import.md) | Preview or apply requirement and criterion changes. |
| [`vt requirement`](docs/cli/requirement.md) | Inspect source, criteria, task links, files, tests and evidence. |
| [`vt status`](docs/cli/status.md) | Summarize verification coverage for the current revision. |
| [`vt verify`](docs/cli/verify.md) | Preview and approve automated checks. |
| [`vt evidence add-manual`](docs/cli/evidence.md) | Record a human review for a manual criterion. |
| [`vt evidence export`](docs/cli/evidence-export.md) | Write a signed bundle with the evidence of one commit. |
| [`vt evidence import`](docs/cli/evidence-import.md) | Validate and record a trusted evidence bundle. |
| [`vt evidence keygen`](docs/cli/evidence-keygen.md) | Create a key pair for signing evidence bundles. |
| [`vt history`](docs/cli/history.md) | Read attempts per requirement, a verification trend across revisions or flaky checks. |
| [`vt history doctor`](docs/cli/history-doctor.md) | Inspect local security controls and their limits. |
| [`vt history stats`](docs/cli/history-stats.md) | Compare logical payloads, storage savings and database size. |
| [`vt history status`](docs/cli/history-status.md) | Inspect partial runs and synchronization support. |
| [`vt diff`](docs/cli/diff.md) | Compare revisions and identify affected checks and regressions. |
| [`vt report`](docs/cli/report.md) | Export states, evidence and revision comparisons. |
| [`vt badges`](docs/cli/badges.md) | Generate SVG, Shields JSON and Markdown from verification results. |
| [`vt gate`](docs/cli/gate.md) | Evaluate quality policies against recorded evidence. |
| [`vt release verify`](docs/cli/release-verify.md) | Assess a release candidate against the previous release. |
| [`vt integrate`](docs/cli/integrate.md) | Install or update the project skill for coding agents. |
| [`vt profiles discover`](docs/cli/profiles-discover.md) | Propose reusable profiles for tests that no profile runs. |
| [`vt profiles migrate`](docs/cli/profiles-migrate.md) | Move repeated profiles into reusable ones without changing their checks. |
| [`vt suggest`](docs/cli/suggest.md) | Suggest existing tests for criteria without tests. |
| [`vt requests`](docs/cli/requests.md) | Review and approve what agents request: verification runs, test links and manual reviews. |
| [`vt mcp serve`](docs/cli/mcp.md) | Serve read-only project queries over MCP stdio. |

## Examples

| Example | Shows |
| --- | --- |
| [downstream-js](examples/downstream-js/) | OpenSpec and Node tests verified in GitHub Actions with a pinned release |
| [http-contract](examples/http-contract/) | An OpenAPI contract check and a mutation pilot that detects a missing field |
| [dependency-scan](examples/dependency-scan/) | A pinned OSV-Scanner run read natively by vt: pass, violation, missing database and timeout |
| [go-vulncheck](examples/go-vulncheck/) | A pinned govulncheck policy for VeriTrellis's own Go module |
| [pytest](examples/pytest/) | Parametrized pytest node IDs as selectors |
| [junit-xml](examples/junit-xml/) | Node tests verified case by case from JUnit XML, then a regression |
| [mutation-report](examples/mutation-report/) | A StrykerJS mutation score read natively by vt, with the mutants that survived |
| [badges](examples/badges/) | Publishing badges from GitLab CI |
| [evidence-portability](examples/evidence-portability/) | Verify in one CI job and gate another with a signed evidence bundle |
| [spec-kit](examples/spec-kit/), [spec-kitty](examples/spec-kitty/), [kiro](examples/kiro/), [bmad](examples/bmad/), [zeespec](examples/zeespec/), [spectorque](examples/spectorque/), [YAML](examples/requirements.vt.yaml) | Minimal inputs for each importer |

## Principles

- **Evidence first.** A claim counts as verified only with evidence.
- **Independence.** Verification does not trust the agent that wrote the code.
- **Determinism.** The same context and results give the same verdict.
- **Local-first.** Core operation works without external services.
- **Provider independence.** No particular AI provider is required.
- **Transparency.** Every status explains why it was reached.

## Documentation

- [CLI reference](docs/cli/README.md)
- [Configuration](docs/configuration.md) and [test mappings](docs/test-mappings.md)
- [Architecture](docs/architecture.md): importers, runners and the MCP server
- [Security and execution](docs/security.md) and [privacy policy](PRIVACY.md)
- [Quality gates](docs/quality-gates.md)
- [Dependency scanning](docs/dependency-scanning.md) in a real project
- [Data model](docs/data-model.md)
- [Stability and compatibility](docs/stability.md): what stays compatible across releases
- [Self-verification](docs/self-verification.md)
- [Grouping benchmark](docs/grouping-benchmark.md): grouped and standalone runs compared
- [Troubleshooting](docs/troubleshooting.md)
- [Style guide](docs/style-guide.md)
- [Specifications](openspec/specs/), [design](DESIGN.md) and [roadmap](ROADMAP.md)

## Development

Run `go test ./...` and `go vet ./...` before submitting a change. Use
[OpenSpec changes](openspec/changes/) for changes to supported behavior and
follow the [implementation guide](docs/implementation-plan.md) to verify them
with `vt`.

## License

VeriTrellis is licensed under the [Apache License, Version 2.0](LICENSE).
Native release archives include `LICENSE` and `THIRD_PARTY_NOTICES.txt` with
the terms and notices for Go and the dependencies used by that build.
