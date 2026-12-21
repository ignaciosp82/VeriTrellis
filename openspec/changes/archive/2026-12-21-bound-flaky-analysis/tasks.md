## 1. Analysis
- [x] 1.1 Count groups in SQL and read attempts only for listed groups without `--all`
- [x] 1.2 Keep the single ordered pass for `--all`

## 2. MCP
- [x] 2.1 Page `get_flaky_checks` with `limit`, `cursor`, `total` and `next_cursor`, keeping all evidence IDs

## 3. Validation and documentation
- [x] 3.1 `TestTestQualityListedAttempts`: default listing equals `--all` restricted to listed groups across requirements, revisions, contexts, imported records, equal and reversed timestamps, every result and a retired criterion
- [x] 3.2 `TestFlakyChecksPages`: every check once with its evidence, default page equals the CLI result, changed checks and bad limits rejected; `TestFlakyChecks` keeps CLI and MCP parity
- [x] 3.3 `BenchmarkTestQuality` for consistent, mixed and error-heavy histories, listed and `--all`
- [x] 3.4 Map EVD-010-05 and MCP-005-02 and add their profiles
- [x] 3.5 Document in docs/cli/history.md and docs/cli/mcp.md
- [x] 3.6 Merge the deltas into openspec/specs and archive the change
