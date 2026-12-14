# Health API

## Requirements

### Requirement: HTTP-001 Expose a stable health response

The service SHALL expose its readiness and version to HTTP consumers.

#### Scenario: HTTP-001-01 Return the health response contract

- **GIVEN** a running health service
- **WHEN** a consumer sends `GET /health`
- **THEN** the service responds with HTTP 200 and JSON that conforms to `openapi.json`, including `status` and `version`

### Requirement: HTTP-002 Assess the sensitivity of the health contract test

The pilot SHALL exercise the contract test against controlled changes to the health service.

#### Scenario: HTTP-002-01 Classify planned mutations

- **GIVEN** a passing baseline and three isolated mutations of the health service
- **WHEN** the contract test runs against each mutation
- **THEN** it distinguishes a detected contract violation, a surviving change, and an execution error
