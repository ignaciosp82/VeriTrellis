## Decisions

- Tag `v0.6.0-rc.1` and `v0.6.0` on the same commit (1924342, the merge of PR #80), already checked by project CI. The database schema is unchanged (8), so no migration note is needed. The release notes call out one MCP behavior change: `list_requirements` returns 50 requirements per page by default.
- A review of main before the candidate found no functional bugs. It added `summary` to `get_verification_trend`, whose default response was about 104 KB on a project with 120 requirements (PR #80).
- The macOS job of the candidate commit's CI stalled in the runner's Go setup; it was cancelled and re-run once and passed. The candidate and stable release workflows passed on the first attempt.
- The pilot branches only change `VT_VERSION`, with new commits and merges and no history rewrite. Every receipt job is repeated with the new templates.
