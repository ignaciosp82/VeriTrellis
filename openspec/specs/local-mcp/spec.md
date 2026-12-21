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

### Requirement: MCP-003 Expose the verification trend

`get_verification_trend` SHALL return the same verification trend as `vt history --trend --format json` for an optional limit of 1 to 100 first-parent revisions, defaulting to 10, without running checks or changing the project database, and SHALL offer a summary without the per-requirement lists of each revision.

#### Scenario: MCP-003-01 Match the CLI trend through MCP

- **GIVEN** a project with a regression, a recovery and a revision without evidence
- **WHEN** an MCP client calls `get_verification_trend` with the default limit and with a limit that starts on the gap
- **THEN** each result equals the CLI JSON for the same limit, invalid limits are rejected and the database is unchanged

#### Scenario: MCP-003-02 Summarize the trend

- **GIVEN** the same project
- **WHEN** an MCP client calls `get_verification_trend` with `summary`
- **THEN** every revision keeps the counts, gap flag, scope changes, regressions and recoveries of the CLI JSON and no revision lists its requirements

### Requirement: MCP-004 Bound requirement queries

`get_project_status` and `list_requirements` SHALL offer a summary without criteria, and `list_requirements` SHALL return requirements in pages with a stable order and an opaque cursor bound to the revision.

#### Scenario: MCP-004-01 Page through every requirement once

- **GIVEN** a project with more matching requirements than one page
- **WHEN** an MCP client follows `next_cursor` from the first page until it is absent
- **THEN** every matching requirement appears exactly once, and summary results keep the counts of `vt status` without criteria

#### Scenario: MCP-004-02 Reject a cursor from another state

- **GIVEN** a cursor issued by `list_requirements`
- **WHEN** a client passes it after the revision, the state filter or the requirement list changed
- **THEN** the server rejects the request and asks for the first page

#### Scenario: MCP-004-03 Evaluate the project once per listing

- **GIVEN** a clean worktree and a client that follows `next_cursor` through a listing, with or without a state filter
- **WHEN** nothing that status reads changes between pages
- **THEN** the server evaluates project status once for the whole listing, and new evidence, a reimport, a new commit or a changed configuration, mapping or profile executable makes the next page evaluate status again, with the same order and cursor checks

### Requirement: MCP-005 Expose flaky checks

`get_flaky_checks` SHALL return the same analysis as `vt history --flaky --format json`, with the listed checks in pages that keep every evidence ID, without executing checks or changing the project database.

#### Scenario: MCP-005-01 Match the CLI flaky analysis through MCP

- **GIVEN** a project with a flaky check, a timeout-only check and consistent checks
- **WHEN** an MCP client calls `get_flaky_checks`
- **THEN** the result equals the CLI JSON and the database is unchanged

#### Scenario: MCP-005-02 Page flaky checks without dropping evidence

- **GIVEN** more listed checks than one page
- **WHEN** an MCP client follows `next_cursor` from the first `get_flaky_checks` page until it is absent
- **THEN** every listed check appears once with all its evidence IDs, each page carries the counts and the `total` of listed checks, and a cursor issued before the listed checks changed is rejected
