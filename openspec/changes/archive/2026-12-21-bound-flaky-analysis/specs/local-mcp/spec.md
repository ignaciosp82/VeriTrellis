## MODIFIED Requirements

### Requirement: MCP-005 Expose flaky checks

`get_flaky_checks` SHALL return the same analysis as `vt history --flaky --format json`, with the listed checks in pages that keep every evidence ID, without executing checks or changing the project database.

#### Scenario: MCP-005-02 Page flaky checks without dropping evidence

- **GIVEN** more listed checks than one page
- **WHEN** an MCP client follows `next_cursor` from the first `get_flaky_checks` page until it is absent
- **THEN** every listed check appears once with all its evidence IDs, each page carries the counts and the `total` of listed checks, and a cursor issued before the listed checks changed is rejected
