## Decisions

- Embed one skill in the Go binary. Install it in `.claude/skills` for Claude Code and `.agents/skills` for Codex and OpenCode. Preserve a locally edited skill.
- Link tests at criterion scope in the existing YAML mappings, using a selector matched by the existing TOML profile. The skill uses approval digests from preview and reports persisted evidence.
- Offer JSON requirement details and single or changed verification previews using existing domain services. Expose execution arguments and approval, without exposing environment values.
