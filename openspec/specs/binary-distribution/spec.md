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

### Requirement: DST-002 Verify a published release from a downstream project

A JavaScript project SHALL be able to install a pinned release and verify a linked scenario with the published CLI on Linux, Windows, and macOS in GitHub Actions.

#### Scenario: DST-002-01 Run downstream verification

- **GIVEN** digest-verified release archives and a JavaScript project with a mapped test
- **WHEN** CI runs the approved verification batch for the passing implementation on Linux, Windows, and macOS and for the failing implementation on Linux
- **THEN** each passing job records current passing evidence, the Linux failure exits unsuccessfully with recorded failure evidence, and every job uploads its verification plan and reports
