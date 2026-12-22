## ADDED Requirements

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
