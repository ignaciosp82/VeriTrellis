# vt integrate

Install or update the project skill for coding agents.

## Usage

```text
vt integrate [--agent <name>]... [--force] [--check]
```

## Arguments and options

| Argument | Meaning |
| --- | --- |
| `--agent` | Optional and repeatable. Agent whose skill directory receives the skill. Defaults to `agents`, the shared `.agents/skills` location. |
| `--force` | Replace skill files that have local edits. |
| `--check` | Report whether each selected copy is current, without writing. Exits 1 when a copy is missing, outdated or edited. |

## Prerequisites

Run from the project root with write access and put vt on the agent's PATH. Commit the installed directory so everyone working on the project, and the agents in CI, get the same skill.

## Supported agents

Most agents read the open [Agent Skills](https://agentskills.io) location `.agents/skills`, so one installation serves them all. Agents that share a directory are written once.

| `--agent` | Directory | Agents |
| --- | --- | --- |
| `agents` (default), `codex`, `opencode`, `copilot`, `cursor`, `gemini-cli`, `windsurf`, `amp`, `goose`, `cline`, `junie`, `pi` | `.agents/skills` | Codex, OpenCode, GitHub Copilot, Cursor, Gemini CLI, Windsurf, Amp, Goose, Cline, Junie, Pi and other agents that follow the Agent Skills layout |
| `claude-code`, `thinkrail` | `.claude/skills` | Claude Code and ThinkRail. GitHub Copilot also reads this directory. |
| `kiro` | `.kiro/skills` | Kiro IDE and Kiro CLI |
| `continue` | `.continue/skills` | Continue |
| `trae` | `.trae/skills` | Trae |

ThinkRail loads project skills only after you trust the project.

## What is installed

The skill lives in `<directory>/veritrellis/`. `SKILL.md` holds the daily workflow: inspect a requirement, link a test to its criterion, preview and approve verification, check what a change affects and investigate failures. The agent opens the files in `references/` only when it needs them: project setup, runner profiles, release tasks (gates, badges, reports and signed evidence) and the read-only MCP tools.

`.veritrellis-skill.json` records the hash of each installed file. It lets a later vt release tell an unedited copy, which it updates in place, from one with local edits, which it leaves alone. Copies installed by v0.4.0 and earlier, which have no manifest, are recognized and updated too.

## Examples

```sh
vt integrate
vt integrate --agent claude-code --agent kiro
vt integrate --check
```

Run `vt integrate --check` in CI to catch a skill that is older than the vt release in use. After upgrading vt, run `vt integrate` with the same agents and commit the result.

## Example output

```text
Skill available at: .agents/skills/veritrellis/SKILL.md
```

An update prints `Skill updated at:`. With `--check`, each copy prints `Skill current:`, `Skill missing:`, `Skill outdated:` or `Skill edited locally:`.

## Exit codes

0 on success, and with `--check` when every selected copy is current. 1 on error, when local edits block the installation, or when `--check` finds a copy that is not current.

## Common errors

If the installer reports local edits, it writes nothing. Compare the edited files with the [bundled skill](https://github.com/ignaciosp82/VeriTrellis/tree/main/internal/project/agent_skill), keep what you need elsewhere, and rerun with `--force`.

A manifest that is not valid JSON, or that names a file outside the skill directory, stops the installation. vt never follows links in the skill path. Rerun with `--force` to rewrite the manifest and every file.

## Related commands

[vt mcp serve](mcp.md) · [Command index](README.md) · [Troubleshooting](../troubleshooting.md)
