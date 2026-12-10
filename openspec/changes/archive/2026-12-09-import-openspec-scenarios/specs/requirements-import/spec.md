## ADDED Requirements

### Requirement: IMP-005 Discover current OpenSpec capabilities

VeriTrellis SHALL discover current OpenSpec capability documents under `openspec/specs/`.

#### Scenario: IMP-005-01 Scan current capability specs

- **GIVEN** a capability spec under `openspec/specs/` and a proposal under `openspec/changes/`
- **WHEN** the user runs `vt scan`
- **THEN** the CLI lists the current capability's importable requirements and scenarios as OpenSpec and excludes the proposal

### Requirement: IMP-006 Apply a reviewed OpenSpec import

`vt requirements import` SHALL preview the OpenSpec import plan and require `--apply` to persist it.

#### Scenario: IMP-006-01 Apply an explicit import

- **GIVEN** an initialized project with an importable OpenSpec requirement and scenario
- **WHEN** the user runs `vt requirements import` followed by `vt requirements import --apply`
- **THEN** the first command reports the plan without storing the requirement, and the second reports the plan and stores the requirement and criterion
