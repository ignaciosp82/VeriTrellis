## ADDED Requirements

### Requirement: DOC-002 Publish compatibility commitments

VeriTrellis SHALL document which surfaces stay compatible across releases (commands, flags and exit codes, JSON output, configuration files, the database migration policy, MCP tools, evidence bundles and release assets), what is excluded, and how surfaces are deprecated.

#### Scenario: DOC-002-01 Keep the stable inventory current

- **WHEN** self-verification checks the reference
- **THEN** the stability guide lists exactly the CLI commands, the MCP tools, the database schema version, the evidence bundle schema and the release targets of the checked revision
