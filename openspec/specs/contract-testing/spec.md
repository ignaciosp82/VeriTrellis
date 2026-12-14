# contract-testing Specification

## Purpose

Record revision-bound evidence from HTTP contract tests linked to imported scenarios.

## Requirements

### Requirement: CTR-001 Verify an HTTP response contract as requirement evidence

VeriTrellis SHALL support verifying a scenario through an approved command that checks a real HTTP response against its declared OpenAPI contract.

#### Scenario: CTR-001-01 Accept a conforming response

- **GIVEN** a mapped scenario and a service response that satisfies the OpenAPI status, media type and response schema
- **WHEN** the approved contract test sends the HTTP request
- **THEN** the check passes and vt records passing evidence for the scenario and revision

#### Scenario: CTR-001-02 Detect a missing required response field

- **GIVEN** a passing base revision and a proposed revision that omits an OpenAPI required response field
- **WHEN** the same mapped test runs on the proposed revision
- **THEN** the test fails with the missing field diagnostic and vt reports a regression with passing and failing evidence for the two revisions
