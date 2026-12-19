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

#### Scenario: MCP-001-03 Describe the server without a project

- **GIVEN** a server started without an available initialized project
- **WHEN** an MCP client lists tools and calls one
- **THEN** it receives all tools with titles and complete read-only hints, and each call returns an error that explains how to configure the project

### Requirement: MCP-002 Explain inferred impact

`get_affected_requirements` SHALL return inferred candidates with their dependency path and origin separately from explicitly linked requirements when a dependency graph is configured.

#### Scenario: MCP-002-01 Return inferred candidates with paths

- **GIVEN** a project with `impact.graph` and a changed shared dependency
- **WHEN** an MCP client calls `get_affected_requirements` with that path
- **THEN** the result lists the inferred criteria with paths, keeps `potentially_affected` explicit, and changes nothing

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
