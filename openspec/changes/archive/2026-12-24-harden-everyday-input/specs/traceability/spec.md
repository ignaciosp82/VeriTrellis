## MODIFIED Requirements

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
