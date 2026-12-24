# Traceability

## Purpose

Connect requirements and scenarios to tasks, files, tests, and evidence (CA-003, CA-006).

## Requirements

### Requirement: TRC-001 Expose traceability

The CLI SHALL show a requirement's criteria, linked tasks, implementation files, tests, and evidence history.

#### Scenario: TRC-001-01 Inspect a mapped requirement

- **GIVEN** a requirement linked to a task, file, and test with a prior execution
- **WHEN** the user runs `vt requirement <id>`
- **THEN** the output exposes each link, criterion, and recorded result

### Requirement: TRC-002 Link tests to individual criteria

VeriTrellis SHALL resolve explicit criterion mappings to runner test identifiers for automated verification.

#### Scenario: TRC-002-01 Preserve a mapping when a scenario is renamed

- **GIVEN** an imported scenario mapped to a test by its stable identifier
- **WHEN** the scenario title changes and the source is reimported with the same identifier
- **THEN** the mapping still resolves to the same criterion and test

#### Scenario: TRC-002-02 Keep criterion coverage explicit

- **GIVEN** a passing test linked at requirement level only
- **WHEN** the requirement is evaluated
- **THEN** the test appears in traceability and the automated criterion remains unverified

#### Scenario: TRC-002-03 Map requirements and scenarios without an ID

- **GIVEN** a requirement and a scenario whose headings have no ID, and two databases that imported them in a different order
- **WHEN** a mapping names them by source file and heading, and by scenario heading
- **THEN** both databases link the test to the same scenario, and a mapping that uses the `local:` number of one database is rejected

### Requirement: TRC-003 Query configured test mappings

`vt requirement <id>` SHALL display each imported criterion's configured test identifiers and the files that declare those links.

#### Scenario: TRC-003-01 Display a scenario's mapped test

- **GIVEN** an imported scenario and a YAML mapping configured for its ID
- **WHEN** the user inspects the requirement with `vt requirement <id>`
- **THEN** the CLI shows the scenario and its test identifier and mapping source without running the test

#### Scenario: TRC-003-02 Report an unknown criterion ID

- **GIVEN** a mapping for the queried requirement that references an unknown criterion
- **WHEN** the user inspects the requirement
- **THEN** the CLI reports the invalid ID and the mapping file

### Requirement: TRC-004 Link tasks and implementation files

VeriTrellis SHALL expose configured requirement-to-task and criterion-to-task relationships, and use linked implementation files for potential Git impact.

#### Scenario: TRC-004-01 Follow a task from a requirement to a changed file

- **GIVEN** a mapped criterion linked to a task with an implementation file and a verification profile
- **WHEN** the operator inspects the requirement, generates a report and previews a changed batch after that file changes
- **THEN** the CLI exposes the task and file links, and the changed batch selects the criterion's check without treating the links as evidence

#### Scenario: TRC-004-02 Reject an undeclared task reference

- **GIVEN** a requirement mapping that references a task ID with no declaration
- **WHEN** the operator queries its traceability
- **THEN** the CLI identifies the unknown task and the mapping that references it

#### Scenario: TRC-004-03 Link a file with brackets in its name

- **GIVEN** a criterion linked to `app/[id]/page.tsx`
- **WHEN** vt reads the mapping
- **THEN** the link is accepted as a literal path, and a path with `*` or `?` is rejected
