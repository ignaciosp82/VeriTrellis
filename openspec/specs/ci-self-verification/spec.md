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
