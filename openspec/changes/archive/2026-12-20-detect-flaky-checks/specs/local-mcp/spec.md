## ADDED Requirements

### Requirement: MCP-005 Expose flaky checks

`get_flaky_checks` SHALL return the same analysis as `vt history --flaky --format json` without executing checks or changing the project database.

#### Scenario: MCP-005-01 Match the CLI flaky analysis through MCP

- **GIVEN** a project with a flaky check, a timeout-only check and consistent checks
- **WHEN** an MCP client calls `get_flaky_checks`
- **THEN** the result equals the CLI JSON and the database is unchanged
