## ADDED Requirements

### Requirement: CI-002 Verify the Docker isolation boundary in CI

CI SHALL execute the Docker isolation example through vt using a digest-pinned image and retain passing evidence on the snapshot revision.

#### Scenario: CI-002-01 Execute the isolation check in a real Docker engine

- **GIVEN** a Linux Docker engine with the pinned image available
- **WHEN** CI previews and approves the plan for EXE-006-01
- **THEN** the criterion is VERIFIED with current passing evidence and the container's temporary output is absent from the host project
