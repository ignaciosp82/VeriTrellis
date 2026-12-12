# ci-self-verification Specification

## Purpose

Verify the current VeriTrellis specifications in CI using configured profiles and retain revision-bound evidence.

## Requirements

### Requirement: CI-001 Verify VeriTrellis with its own CLI

VeriTrellis CI SHALL verify the configured automated checks on an isolated Git revision and retain the evidence report.

#### Scenario: CI-001-01 Select configured checks and disclose exclusions

- **GIVEN** imported scenarios with automated and manual mappings
- **WHEN** CI builds the verification plan
- **THEN** configured automated checks are selected and manual or unconfigured checks are reported separately

### Requirement: CI-002 Verify the Docker isolation boundary in CI

CI SHALL execute the Docker isolation example through vt using a digest-pinned image and retain passing evidence on the snapshot revision.

#### Scenario: CI-002-01 Execute the isolation check in a real Docker engine

- **GIVEN** a Linux Docker engine with the pinned image available
- **WHEN** CI previews and approves the plan for EXE-006-01
- **THEN** the criterion is VERIFIED with current passing evidence and the container's temporary output is absent from the host project
