## ADDED Requirements

### Requirement: MCP-003 Expose the verification trend

`get_verification_trend` SHALL return the same verification trend as `vt history --trend --format json` for an optional limit of 1 to 100 first-parent revisions, defaulting to 10, without running checks or changing the project database.

#### Scenario: MCP-003-01 Match the CLI trend through MCP

- **GIVEN** a project with a regression, a recovery and a revision without evidence
- **WHEN** an MCP client calls `get_verification_trend` with the default limit and with a limit that starts on the gap
- **THEN** each result equals the CLI JSON for the same limit, invalid limits are rejected and the database is unchanged
