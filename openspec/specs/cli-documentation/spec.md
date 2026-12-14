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
