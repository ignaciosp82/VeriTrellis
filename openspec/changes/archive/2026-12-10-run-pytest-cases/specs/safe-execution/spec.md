## ADDED Requirements

### Requirement: EXE-005 Verify the exact pytest node

VeriTrellis SHALL use structured pytest results for the exact node selected by an approved pytest profile.

#### Scenario: EXE-005-01 Normalize pytest case outcomes

- **GIVEN** approved pytest profiles selecting an exact parameterized case, a failing case, a skipped case, a fixture error and a missing case
- **WHEN** the operator verifies the mapped criteria
- **THEN** the CLI records passing, failing, skipped and error outcomes for the corresponding checks, and gives no passing credit to a missing case
