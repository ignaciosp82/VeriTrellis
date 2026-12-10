# local-mcp Specification

## Purpose

Allow coding agents to query verification data from one local VeriTrellis project over MCP stdio.

## Requirements

### Requirement: MCP-001 Query verification through a local read-only server

VeriTrellis SHALL provide a project-scoped MCP server over stdio with typed queries for status, requirements, failures, coverage, impact and latest evidence.

#### Scenario: MCP-001-01 Read project verification through stdio

- **GIVEN** an imported project with mapped tests and persisted evidence
- **WHEN** an MCP client lists tools and requests verification data
- **THEN** it receives structured results, consistent with CLI status when verification context can be assessed without Docker

#### Scenario: MCP-001-02 Keep queries read-only and project-scoped

- **GIVEN** a server bound to a single local project
- **WHEN** a client sends invalid input or attempts a mutation
- **THEN** the server rejects the request without running a test or changing the project database
