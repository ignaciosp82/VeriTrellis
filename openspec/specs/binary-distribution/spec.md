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

### Requirement: DST-003 Validate pull request evolution before promoting a release candidate

Before publishing a stable release that enables pull request evolution in the reusable workflow, VeriTrellis SHALL validate the official candidate in the downstream pilot and SHALL tag the stable release on the commit of the validated candidate.

#### Scenario: DST-003-01 Verify a regression and a recovery with the official candidate

- **GIVEN** a digest-verified official release candidate and JavaScript pilot pull requests that introduce and fix a regression
- **WHEN** GitHub Actions verifies the base and proposed merge revisions with the candidate
- **THEN** the regression job fails with a confirmed regression, the recovery job passes with a confirmed recovery, and both publish their summaries and evidence reports

### Requirement: DST-004 Include license documents in native releases

VeriTrellis SHALL package LICENSE and THIRD_PARTY_NOTICES.txt with each native executable and check their contents before running the packaged executable.

#### Scenario: DST-004-01 Check packaged license documents

- **WHEN** a release archive is checked
- **THEN** the project license and target-specific Go and dependency notices must match the expected documents
- **AND** missing or modified documents and blank project licenses fail the check
- **AND** TAR entries retain mode 0755 for vt and 0644 for the documents

### Requirement: DST-005 Restrict publication to verified assets

The release workflow SHALL publish only the exact verified archive set and its manifest.

#### Scenario: DST-005-01 Reject unexpected assets

- **WHEN** a local release directory or the uploaded draft includes an unexpected asset
- **THEN** publication stops without deleting the unexpected asset

### Requirement: DST-006 Exclude experimental layouts

Release packages SHALL initialize production databases regardless of ambient build tags.

#### Scenario: DST-006-01 Verify the packaged schema

- **WHEN** an experimental storage tag is present in Go build flags
- **THEN** packaging overrides it and checks the production database identity and version
