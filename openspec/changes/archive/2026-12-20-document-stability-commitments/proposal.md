## Why

Before v1.0.0, users and CI scripts need to know which parts of VeriTrellis they can rely on across releases: the CLI, `veritrellis.toml`, the database migration policy and the MCP tool schemas ([#57](https://github.com/ignaciosp82/VeriTrellis/issues/57)). Today these promises are implicit and scattered over the command pages and the data model.

## What Changes

- New guide `docs/stability.md`: Semantic Versioning rules, the stable surfaces (commands and flags, exit codes, JSON output, configuration files, database, MCP tools, evidence bundles, release assets), what is not covered, the deprecation policy, and a current inventory.
- `scripts/check_cli_docs.py` checks that the inventory lists every CLI command, every MCP tool, the database schema version, the evidence bundle schema and the release targets, so a new surface cannot ship without a decision about its stability.
- Links from README, the CLI index, the data model and DESIGN §18.

## Capabilities

### Modified Capabilities

- `cli-documentation`: new requirement DOC-002 for the compatibility commitments.

## Impact

Documentation and `scripts/check_cli_docs.py` only. No change to the CLI, the database, MCP or bundles. The features in progress in milestone v0.8.0, flaky test detection (#55) and `vt release verify` (#56), are listed as not yet covered; each must add its surface to the inventory when it ships, or the CLI reference check fails.
