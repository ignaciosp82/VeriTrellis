## ADDED Requirements

### Requirement: AGT-002 Guide agents through resolved requests

The installed skill SHALL describe every MCP tool and input that the server offers, and SHALL guide agents to preview a selection, settle ambiguity and read each result.

#### Scenario: AGT-002-01 Follow the request workflow from each agent

- **GIVEN** the skill installed for Codex, Claude Code and OpenCode in a fixture project
- **WHEN** a client with the name of each agent previews, requests and reads a grouped verification that a person approves
- **THEN** the guide in that agent's skill directory names every offered tool and input, the request matches its preview, and the agent reads one passing result with evidence for each check
