## 1. Document

- [x] 1.1 Check the current migration, configuration decoding, exit code, MCP and bundle behavior in the code.
- [x] 1.2 Write `docs/stability.md` with versioning, stable surfaces, exclusions, deprecation, pending work and inventory.
- [x] 1.3 Link it from README, `docs/cli/README.md`, `docs/data-model.md` and DESIGN §18.

## 2. Verify

- [x] 2.1 Check the inventory against the CLI, MCP server, schema version, bundle schema and release targets in `scripts/check_cli_docs.py`.
- [x] 2.2 Confirm the check fails when any inventory entry is missing or stale.
- [x] 2.3 Map DOC-002 in self-verification.

## 3. Archive

- [x] 3.1 Merge the delta into `openspec/specs/cli-documentation` and archive the change.
