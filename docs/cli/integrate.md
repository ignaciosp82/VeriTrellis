# vt integrate

Install the project skill for a coding agent.

## Usage

```text
vt integrate --agent claude-code|codex|opencode
```

## Arguments and options

| Argument | Meaning |
| --- | --- |
| `--agent` | Required. Choose claude-code, codex or opencode. |

## Prerequisites

Run from the project root with write access. Claude Code uses .claude/skills. Codex and OpenCode share .agents/skills. Put vt on the agent’s PATH.

## Examples

```sh
vt integrate --agent codex
```

## Example output

```text
Skill available at: .agents/skills/veritrellis/SKILL.md
```

## Exit codes

0 on success and 1 on error.

## Common errors

Identical installations are safe to repeat. Review local edits if the installer detects a conflict.

## Related commands

[vt mcp serve](mcp.md) · [Command index](README.md) · [Troubleshooting](../troubleshooting.md)
