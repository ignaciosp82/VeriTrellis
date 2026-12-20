# cli-documentation Specification

## Purpose

Keep the command reference, local links and executable examples aligned with the CLI.

## Requirements

### Requirement: DOC-001 Maintain a CLI reference

VeriTrellis SHALL provide a linked README command table, individual command pages and guides for configuration, mappings, quality gates and troubleshooting.

#### Scenario: DOC-001-01 Discover commands and options

- **WHEN** self-verification checks the reference
- **THEN** each command and its supported flags match the CLI and local links resolve

#### Scenario: DOC-001-02 Exercise documented examples

- **WHEN** selected examples run on a disposable project
- **THEN** the CLI accepts the documented arguments and produces the expected output

### Requirement: DOC-002 Publish compatibility commitments

VeriTrellis SHALL document which surfaces stay compatible across releases (commands, flags and exit codes, JSON output, configuration files, the database migration policy, MCP tools, evidence bundles and release assets), what is excluded, and how surfaces are deprecated.

#### Scenario: DOC-002-01 Keep the stable inventory current

- **WHEN** self-verification checks the reference
- **THEN** the stability guide lists exactly the CLI commands, the MCP tools, the database schema version, the evidence bundle schema and the release targets of the checked revision
