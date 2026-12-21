## MODIFIED Requirements

### Requirement: MCP-004 Bound requirement queries

`get_project_status` and `list_requirements` SHALL offer a summary without criteria, and `list_requirements` SHALL return requirements in pages with a stable order and an opaque cursor bound to the revision.

#### Scenario: MCP-004-03 Evaluate the project once per listing

- **GIVEN** a clean worktree and a client that follows `next_cursor` through a listing, with or without a state filter
- **WHEN** nothing that status reads changes between pages
- **THEN** the server evaluates project status once for the whole listing, and new evidence, a reimport, a new commit or a changed configuration, mapping or profile executable makes the next page evaluate status again, with the same order and cursor checks
