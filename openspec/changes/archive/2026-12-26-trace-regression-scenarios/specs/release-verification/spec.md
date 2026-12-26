## MODIFIED Requirements

### Requirement: REL-003 Distinguish release scope changes from missing evidence

Release verification SHALL list verified scope changes in text and JSON and exclude only proven scope changes from regression completeness. Standalone gates and badges SHALL use the same proof while reports retain raw evolution.

#### Scenario: REL-003-01 Verify a new criterion

- **WHEN** a passing target check belongs to a stable criterion absent from the recorded base import
- **THEN** the assessment lists ADDED with target evidence and can approve the release

#### Scenario: REL-003-02 Verify a revised criterion

- **WHEN** both executions passed and the base evidence matches the same check using the original criterion definition
- **THEN** the assessment lists REVISED with both evidence references and can approve the release

#### Scenario: REL-003-03 Keep incomplete and failing checks visible

- **WHEN** the base scope is unknown, an existing check lacks evidence, the execution context also changed or the target fails
- **THEN** the assessment retains the applicable incomplete or rejected decision

#### Scenario: REL-003-04 Require a historical definition for revision credit

- **GIVEN** a revised passing criterion with stable IDs and passing evidence at the base
- **WHEN** the original definition is available at the same path and then the document moves to a path absent at the base
- **THEN** the first assessment reports REVISED with both evidence references and the moved case remains INCOMPLETE with a comparison diagnostic
