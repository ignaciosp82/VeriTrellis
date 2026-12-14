# Health API

## Requirements

### Requirement: HTTP-001 Expose a stable health response

The service SHALL expose its readiness and version to HTTP consumers.

#### Scenario: HTTP-001-01 Return the health response contract

- **GIVEN** a running health service
- **WHEN** a consumer sends `GET /health`
- **THEN** the service responds with HTTP 200 and JSON that conforms to `openapi.json`, including `status` and `version`
