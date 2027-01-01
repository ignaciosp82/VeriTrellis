# CLI reference

Run commands from the project root. Use `vt --version` to identify the installed build and `vt --help` for its command list. These pages describe the repository version. Older releases may have fewer commands. See the [v0.12.0 documentation audit](../cli-audit-v012.md) for reproduction steps and tested examples.

| Command | Description |
| --- | --- |
| [`vt init`](init.md) | Initialize local configuration and SQLite storage. |
| [`vt scan`](scan.md) | Discover importable specifications without saving requirements. |
| [`vt requirements import`](requirements-import.md) | Preview or apply requirement and criterion changes. |
| [`vt requirement`](requirement.md) | Inspect source, criteria, task links, files, tests and evidence. |
| [`vt status`](status.md) | Summarize verification coverage for the current revision. |
| [`vt verify`](verify.md) | Preview and approve automated checks. |
| [`vt evidence add-manual`](evidence.md) | Record a human review for a manual criterion. |
| [`vt evidence export`](evidence-export.md) | Write a signed bundle with the evidence of one commit. |
| [`vt evidence import`](evidence-import.md) | Validate and record a trusted evidence bundle. |
| [`vt evidence keygen`](evidence-keygen.md) | Create a key pair for signing evidence bundles. |
| [`vt history`](history.md) | Read attempts per requirement, a verification trend across revisions or flaky checks. |
| [`vt history doctor`](history-doctor.md) | Inspect local security controls and their limits. |
| [`vt history stats`](history-stats.md) | Compare logical payloads, storage savings and database size. |
| [`vt history status`](history-status.md) | Inspect partial runs and synchronization support. |
| [`vt diff`](diff.md) | Compare revisions and identify affected checks and regressions. |
| [`vt report`](report.md) | Export states, evidence and revision comparisons. |
| [`vt badges`](badges.md) | Generate SVG, Shields JSON and Markdown from verification results. |
| [`vt gate`](gate.md) | Evaluate quality policies against recorded evidence. |
| [`vt release verify`](release-verify.md) | Assess a release candidate against the previous release. |
| [`vt integrate`](integrate.md) | Install or update the project skill for coding agents. |
| [`vt profiles discover`](profiles-discover.md) | Propose reusable profiles for tests that no profile runs. |
| [`vt profiles migrate`](profiles-migrate.md) | Move repeated profiles into reusable ones without changing their checks. |
| [`vt suggest`](suggest.md) | Suggest existing tests for criteria without tests. |
| [`vt requests`](requests.md) | Review and approve what agents request: verification runs, test links and manual reviews. |
| [`vt mcp serve`](mcp.md) | Serve read-only project queries over MCP stdio. |

## Try the examples

Copy the [JavaScript pilot](../../examples/downstream-js/) into a separate Git repository with Node.js available. Commit the files, run `vt init`, preview and apply the import, then inspect `DIS-001`. Output excerpts use illustrative IDs. Replace approval placeholders with the digest of the plan you reviewed. Examples with `HEAD~1` need at least two commits.

See [stability and compatibility](../stability.md) for what scripts can rely on across releases, and [configuration](../configuration.md), [test mappings](../test-mappings.md), [quality gates](../quality-gates.md) and [troubleshooting](../troubleshooting.md).
