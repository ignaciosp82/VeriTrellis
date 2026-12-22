## MODIFIED Requirements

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
