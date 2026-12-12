# binary-distribution Specification

## Purpose

Provide packaged native VeriTrellis executables and a verifiable checksum manifest for each published release.

## Requirements

### Requirement: DST-001 Distribute verified native packages

VeriTrellis SHALL publish versioned Windows, macOS and Linux packages for amd64 and arm64 and a SHA-256 manifest for the final archives.

#### Scenario: DST-001-01 Run the executable extracted from a release package

- **GIVEN** a versioned archive for the current platform
- **WHEN** the archive is extracted and its vt executable is launched
- **THEN** it reports its version and commit, imports and inspects a sample project, and accepts a local MCP query

#### Scenario: DST-001-02 Detect changed or missing release archives

- **GIVEN** a SHA-256 manifest for release archives
- **WHEN** an archive is modified or missing
- **THEN** verification fails before publication
