## ADDED Requirements

### Requirement: MCP-003 Bound requirement queries

`get_project_status` and `list_requirements` SHALL offer a summary without criteria, and `list_requirements` SHALL return requirements in pages with a stable order and an opaque cursor bound to the revision.

#### Scenario: MCP-003-01 Page through every requirement once

- **GIVEN** a project with more matching requirements than one page
- **WHEN** an MCP client follows `next_cursor` from the first page until it is absent
- **THEN** every matching requirement appears exactly once, and summary results keep the counts of `vt status` without criteria

#### Scenario: MCP-003-02 Reject a cursor from another state

- **GIVEN** a cursor issued by `list_requirements`
- **WHEN** a client passes it after the revision, the state filter or the requirement list changed
- **THEN** the server rejects the request and asks for the first page
