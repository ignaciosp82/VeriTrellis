## 1. Skill

- [x] 1.1 Rewrite `SKILL.md` with the daily workflow, impact analysis, failure investigation and safety rules.
- [x] 1.2 Add `references/setup.md`, `runners.md`, `release.md` and `mcp.md`.

## 2. Installer

- [x] 2.1 Embed the skill directory and map agent names to skill directories, with `.agents/skills` as default and repeatable `--agent`.
- [x] 2.2 Write a hash manifest; update unedited and legacy copies; refuse local edits unless `--force`.
- [x] 2.3 Add `--check`.

## 3. Verify

- [x] 3.1 Test installation for every agent, deduplication, legacy update, manifest update, line endings, local edits, `--force`, `--check` and removal of dropped files.
- [x] 3.2 Extend `scripts/check_cli_docs.py` with the skill drift check.
- [x] 3.3 Map AGT-001 scenarios in self-verification.

## 4. Document

- [x] 4.1 Update `docs/cli/integrate.md`, `docs/architecture.md`, README, DESIGN and the landing page in English and Spanish.
- [x] 4.2 Merge the delta into `openspec/specs/agent-integration` and archive the change.
