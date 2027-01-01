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

### Requirement: MCP-006 Request verification for approval

With `mcp.allow_verification_requests = true` the MCP server SHALL let a client record a request to run configured checks, and only a person's approval in the CLI SHALL run it, once, for the project, revision, profile, operation and environment that were reviewed. Without the setting the server SHALL offer read-only queries only.

#### Scenario: MCP-006-01 Keep default sessions read-only

- **GIVEN** a project without the setting, or a running server whose project removed it
- **WHEN** a client lists the tools or calls `request_verification`
- **THEN** every tool of the default session is read-only, the request is refused and nothing is recorded or run

#### Scenario: MCP-006-02 Run an approved request like the CLI

- **GIVEN** a project with the setting, a clean revision and mapped checks
- **WHEN** a client requests a verification and a person approves the digest shown by `vt requests --id`
- **THEN** nothing runs before the approval, the run records the same evidence as `vt verify`, and the client reads the result and evidence ID of each check with `get_request`

#### Scenario: MCP-006-03 Deny other approvals

- **GIVEN** a reviewed request
- **WHEN** its approval is replayed, used at the same time, used for another request, or used after the revision or the environment changed, or after the request was rejected or interrupted
- **THEN** the approval is denied and no check runs

#### Scenario: MCP-006-04 Keep an audit record

- **GIVEN** pending, completed, interrupted, rejected and stale requests
- **WHEN** a person runs `vt requests --all`
- **THEN** each request shows its state, commit, selection, dates, quoted reason and client name, and the outcome of its checks

#### Scenario: MCP-006-05 Keep the outcome while the database is busy

- **GIVEN** an approved request whose checks finished while another verification holds the project database
- **WHEN** vt records the outcome of the request
- **THEN** it waits and records it unless the person cancels, and a client that asks for a new request meanwhile is told to try again later

### Requirement: MCP-007 Propose test links for approval

With `mcp.allow_mapping_proposals = true` the MCP server SHALL let a client propose links from existing tests to a criterion, and only a person's approval in the CLI SHALL apply the exact reviewed change to the mapping file.

#### Scenario: MCP-007-01 Grant each kind of request separately

- **GIVEN** a project that sets only one of the request permissions
- **WHEN** a client lists the tools, and calls the tool again after the permission is removed
- **THEN** only the tool of that permission and `get_request` join the read-only queries, and the later call is refused without a record

#### Scenario: MCP-007-02 Apply the reviewed diff

- **GIVEN** a pending mapping proposal
- **WHEN** a person approves the digest shown with the diff
- **THEN** the mapping file holds the old document plus the proposed links with its comments and layout, no evidence is recorded, and an approval is denied after the file, the commit or the state of the request changed

#### Scenario: MCP-007-03 Reject unknown tests

- **GIVEN** the profiles, Go tests and pytest functions of the worktree
- **WHEN** a client proposes a selector that none of them declares, or one that is already linked
- **THEN** the proposal is refused and nothing is recorded

### Requirement: MCP-008 Draft manual reviews for confirmation

With `mcp.allow_manual_evidence_proposals = true` the MCP server SHALL let a client draft the review of a manual criterion, and it SHALL become evidence only when a person confirms it in the CLI under their name.

#### Scenario: MCP-008-01 Confirm a drafted review

- **GIVEN** a drafted review of a manual criterion at the current commit
- **WHEN** a person approves its digest with their name
- **THEN** one manual review is recorded with that name, the drafted result and the drafted observations, and an approval without a name, with another digest or repeated is denied

### Requirement: MCP-009 Resolve requests like the CLI

Verification requests SHALL select profiles and group compatible checks with the rules of `vt verify`, SHALL explain ambiguous selections before anything is recorded, and an approval SHALL cover only the exact selection and groups that a person reviewed.

#### Scenario: MCP-009-01 Preview the selection and its ambiguity

- **GIVEN** a project that allows verification requests and has mapped selectors that several reusable groups match
- **WHEN** a client calls `preview_verification`, with and without a reusable group as `profile`
- **THEN** it reads the resolved selectors and profiles, the groups that the review will show, the blocked selectors with their candidate groups and the excluded criteria, naming a group settles the ambiguity as in `vt verify`, an ambiguous request is refused, and nothing is recorded or run

#### Scenario: MCP-009-02 Bind the approval to the reviewed groups

- **GIVEN** pending requests for grouped, isolated and narrower selections of the same tests
- **WHEN** a person reviews them and an approval is used for another request, or after the mappings or the commit changed
- **THEN** each review shows the exact groups and commands, the approval is denied and the changed selection needs a new request

#### Scenario: MCP-009-03 Return each result of a shared launch

- **GIVEN** an approved request whose checks share a launch
- **WHEN** the launch passes, has mixed results, or the request stops before reporting every check
- **THEN** `get_request` returns the result, evidence ID and group of every check that was recorded

#### Scenario: MCP-009-04 Warn about ambiguous links

- **GIVEN** a proposed link to a test that several reusable groups match
- **WHEN** a person reviews the proposal
- **THEN** the review says that the link would block verification and names the groups

### Requirement: MCP-010 Scope request reads and approvals

MCP request access SHALL require the corresponding permission at startup and when called. An approval SHALL authorize only the reviewed request in its original workspace and revision.

#### Scenario: MCP-010-01 Independent permissions

- **WHEN** a client requests a disabled kind or reads it after permission removal
- **THEN** deny without disclosing a request, executing a check or changing stored state

#### Scenario: MCP-010-02 Workspace and revision boundaries

- **WHEN** an approval is copied to another workspace, replayed or used after HEAD changes
- **THEN** refuse it without claiming a pending request, changing mappings or recording evidence
