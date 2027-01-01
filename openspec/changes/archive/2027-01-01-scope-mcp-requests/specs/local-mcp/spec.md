## ADDED Requirements

### Requirement: MCP-010 Scope request reads and approvals

MCP request access SHALL require the corresponding permission at startup and when called. An approval SHALL authorize only the reviewed request in its original workspace and revision.

#### Scenario: MCP-010-01 Independent permissions

- **WHEN** a client requests a disabled kind or reads it after permission removal
- **THEN** deny without disclosing a request, executing a check or changing stored state

#### Scenario: MCP-010-02 Workspace and revision boundaries

- **WHEN** an approval is copied to another workspace, replayed or used after HEAD changes
- **THEN** refuse it without claiming a pending request, changing mappings or recording evidence
