## ADDED Requirements

### Requirement: MCP-002 Explain inferred impact

`get_affected_requirements` SHALL return inferred candidates with their dependency path and origin separately from explicitly linked requirements when a dependency graph is configured.

#### Scenario: MCP-002-01 Return inferred candidates with paths

- **GIVEN** a project with `impact.graph` and a changed shared dependency
- **WHEN** an MCP client calls `get_affected_requirements` with that path
- **THEN** the result lists the inferred criteria with paths, keeps `potentially_affected` explicit, and changes nothing
