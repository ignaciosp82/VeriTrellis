# Troubleshooting

Start with `vt --version`, `vt --help` and `git status --short` in the project root. Capture the revision and the full diagnostic when reporting a problem.

| Symptom | What to check |
| --- | --- |
| Command missing | Compare the installed help with the [command index](cli/README.md). Build from source for changes awaiting release. |
| No specifications found | Run [scan](cli/scan.md). Check source paths, importer and file conventions in [configuration](configuration.md). |
| Import conflict | Preview [the import](cli/requirements-import.md), locate duplicate IDs and correct the source before applying. |
| Check excluded | Inspect [requirement details](cli/requirement.md). Compare criterion ID, test selector and profile with the [mapping](test-mappings.md). |
| Mapping rejects `local:` | The number changes between databases. Use the [source and heading](test-mappings.md#items-without-an-id) that `vt requirement` shows. |
| The project must be the Git worktree root | A project in a subdirectory of a repository can import requirements but not verify them, because evidence belongs to a commit of the whole worktree. Run `vt init` in the root. |
| OpenSpec scenario not imported | vt reads direct child headings of `## Requirements` as requirements and their direct children as scenarios, even when levels are skipped. Start headings in column one. Indented examples and headings nested inside a scenario stay in its text. With a `## Purpose` section, named scenarios need body text. Heading-only fragments without that section retain their criteria. LF, CRLF and CR are supported. |
| Dirty worktree | The error names the files. Commit them or add generated ones to `.gitignore`. Store report output outside the checkout and commit intended changes before collecting evidence. |
| Execution blocked | Check the selected execution mode, local executable or Docker image. Review the [security model](security.md). |
| Docker engine did not answer | The local engine took more than 20 seconds to reply. Check that Docker has finished starting and repeat the command. |
| Approval mismatch | Preview the same selection again and review the new command and revision before approving. |
| Historical pass but current status pending | Compare the latest attempt with current source, revision, profile and environment. Reimport changed criteria and verify again. |
| Missing comparison | Fetch the ancestor, which a shallow clone in CI does not have, and collect both revisions in one database. See [diff](cli/diff.md). |
| Gate returns 2 | Read each JSON rule's reason. Supply an explicit base for regressions and resolve missing evidence. See [quality gates](quality-gates.md). |
| MCP client cannot start | Configure absolute paths and reserve standard output for protocol messages. See [MCP](cli/mcp.md). |
| Database does not exist here | Git does not carry the database. Run [init](cli/init.md) in the new clone, then import the requirements. |
| Project database in use | Another vt command is running a check and holds the database until it ends. Wait and repeat the command. |
| Agent request cannot be approved | It belongs to another commit or was already decided. Ask for a new one. See [vt requests](cli/requests.md). |
