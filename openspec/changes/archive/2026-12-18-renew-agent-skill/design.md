## Context

Agents choose a skill by its description and load its body when a task
matches. The Agent Skills format lets a skill ship extra files that the agent
reads on demand. Most agents (Codex, OpenCode, GitHub Copilot, Cursor, Gemini
CLI, Windsurf, Amp, Goose, Cline, Junie, Pi) read project skills from
`.agents/skills`. Claude Code reads `.claude/skills`, which GitHub Copilot and
ThinkRail also read. Kiro, Continue and Trae use their own directories.

## Decisions

- **One skill with references, not several skills.** Every task goes through
  the same CLI, and the daily loop dominates; setup and CI happen once per
  project. One skill avoids overlapping descriptions. `SKILL.md` stays short
  and links `references/setup.md`, `runners.md`, `release.md` and `mcp.md`.
- **Agent names map to directories.** Aliases exist so users find their agent
  in the help and docs; agents sharing a directory are installed once. The
  default is `agents` because it serves the most agents.
- **Manifest of hashes.** `.veritrellis-skill.json` stores the SHA-256 of each
  file, computed with CRLF normalized to LF so Git line-ending conversion is
  not an edit. A file equal to the bundle is current; equal to the manifest is
  outdated and replaced; anything else is a local edit. Files dropped from the
  bundle are removed when unedited.
- **Untrusted manifest.** The manifest is project content. Names must be
  plain relative paths inside the skill directory, links anywhere in the skill
  path are refused, and an invalid manifest stops the installation unless
  `--force` rewrites it.
- **Legacy copies.** Releases up to v0.4.0 installed one SKILL.md without a
  manifest. Its hashes (two versions) are frozen in the code, so an unedited
  copy updates; any other SKILL.md without a manifest is a local edit.
- **Local edits block the whole run.** Without `--force`, vt writes nothing
  if any selected copy is edited, and names the files. Writing a side file
  such as `SKILL.md.new` was rejected: it looks like success while the agent
  keeps the old skill.
- **Check mode** never writes and fails unless every copy is current, so CI
  can catch a skill older than the vt in use. It cannot be combined with
  `--force`.
- **Drift check.** The CLI documentation check reads every Markdown file of
  the skill: each command in `vt --help` must appear, and every `vt` command in
  code spans and code blocks must name a real command with flags it accepts.
- **Safety rules in the skill.** Approve only previewed plans the person saw,
  never record manual reviews on the agent's own judgment, never handle private
  signing keys, and treat mappings and previews as pending evidence.

## Risks

- Agent directories change. The mapping is one table in
  `internal/project/agent_skill.go` and one in `docs/cli/integrate.md`.
- The skill describes commands in prose that the drift check cannot verify.
  It catches missing commands and wrong flags, not wrong explanations.
