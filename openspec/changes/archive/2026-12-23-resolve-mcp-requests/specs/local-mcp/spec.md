## ADDED Requirements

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
