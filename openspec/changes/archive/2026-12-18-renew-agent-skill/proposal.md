## Why

The skill installed by `vt integrate` only describes the first workflow vt
supported: map a test to a criterion, preview and approve verification, read
the report. Since then vt gained status, diff and the dependency graph, batch
and changed selection, manual reviews, history and trends, JUnit XML runners,
Docker isolation, gates, badges, signed evidence bundles and MCP tools, and the
skill mentions none of them. The installer cannot update a copy installed by an
earlier release either, so projects keep the old skill forever. Meanwhile most
coding agents now read the open Agent Skills location `.agents/skills`, which
vt only targets for Codex and OpenCode
([#69](https://github.com/ignaciosp82/VeriTrellis/issues/69)).

## What Changes

- Rewrite the skill as one `veritrellis` skill: a short `SKILL.md` with the
  daily workflow and rules, and `references/` for setup, runners, release
  tasks and MCP that agents open only when needed.
- `vt integrate` installs into `.agents/skills` by default. `--agent` is
  optional and repeatable, accepts aliases for agents that read that location
  (copilot, cursor, gemini-cli, windsurf, amp, goose, cline, junie, pi, codex,
  opencode) and adds `claude-code` and `thinkrail` (`.claude/skills`), `kiro`,
  `continue` and `trae`. Shared directories are written once.
- A `.veritrellis-skill.json` manifest records the hash of each installed
  file. Later releases update files that still match it, and SKILL.md files
  installed by v0.4.0 and earlier, and refuse local edits unless `--force`.
- `vt integrate --check` reports missing, outdated or edited copies without
  writing and exits 1 unless every copy is current.
- `scripts/check_cli_docs.py` fails when the skill omits a command or shows an
  unknown command or flag.

## Capabilities

### Modified Capabilities

- `agent-integration`: more agents, the expanded skill, safe updates, the
  check mode and the drift check.

## Impact

`internal/project/agent_skill*` (embedded skill tree and installer),
`cmd/vt` (flags, output, tests), `scripts/check_cli_docs.py`, docs
(`docs/cli/integrate.md`, `docs/architecture.md`, README, DESIGN 10 and 16),
the landing page in English and Spanish, and self-verification mappings.
`vt integrate` without `--agent` now succeeds instead of failing.
