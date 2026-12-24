# revision-comparison Specification

## Purpose

Identify checks potentially affected by Git changes, directly or through a declared dependency graph, and compare evidence across
revisions to distinguish regressions from preexisting failures and missing results.

## Requirements

### Requirement: REG-001 Compare verification evidence between revisions

VeriTrellis SHALL distinguish a regression from a preexisting failure or a missing comparable result by comparing evidence on the base and head revisions.

#### Scenario: REG-001-01 Report a confirmed regression

- **GIVEN** a mapped file changed between two commits and the same check passed on the base
- **WHEN** an approved changed batch records a comparable failure on the head and the operator runs `vt diff`
- **THEN** the CLI reports a regression with the base and head evidence

#### Scenario: REG-001-02 Explain a base missing from a shallow clone

- **GIVEN** a shallow clone without the base commit
- **WHEN** the user compares revisions
- **THEN** the error says that the clone is shallow and how to fetch the history

### Requirement: REG-002 Select affected checks

`vt verify --changed` SHALL select configured checks through explicit file relationships and require approval of the exact batch.

#### Scenario: REG-002-01 Preview a subset without executing tests

- **GIVEN** a mapped changed file, a changed file with unknown impact, and an unrelated configured check
- **WHEN** the operator previews the changed batch
- **THEN** the plan selects the mapped check, lists the unknown file, and creates no evidence

### Requirement: REG-003 Infer affected checks through a dependency graph

When `impact.graph` is configured, VeriTrellis SHALL trace changed files through reverse dependencies of the versioned graph, report each reached criterion once as an inferred candidate with its dependency path and origin, keep inferred candidates distinct from explicit links, and never report a file outside the graph as unaffected.

#### Scenario: REG-003-01 Infer a criterion through a shared dependency with a cycle

- **GIVEN** a graph where two linked modules depend on a changed shared module and on each other
- **WHEN** the operator runs `vt diff --format json`
- **THEN** each reached criterion is listed once as inferred with its origin and shortest path, the traversal ends, and the explicit candidate stays in `potentially_affected`

#### Scenario: REG-003-02 Flag missing graph data as unknown

- **GIVEN** a changed file that no module covers and a changed file whose dependents have no links
- **WHEN** the operator runs `vt diff --format json`
- **THEN** both stay in unknown impact with the reasons `not_in_graph` and `no_linked_dependents`

#### Scenario: REG-003-03 Select inferred checks for approval

- **GIVEN** an explicit candidate, an inferred candidate and an unrelated check
- **WHEN** the operator previews `vt verify --changed`
- **THEN** the plan selects both candidates with their origin, reports the subset against all runnable checks, and `--explicit-only` drops the inferred one

#### Scenario: REG-003-04 Reject an invalid graph

- **GIVEN** a graph with a dependency on a missing module
- **WHEN** the operator previews `vt verify --changed`
- **THEN** the command fails with the graph error and selects no checks

#### Scenario: REG-003-05 Keep behaviour without a graph

- **GIVEN** a project without `impact.graph`
- **WHEN** the operator runs `vt diff` and `vt verify --changed --dry-run`
- **THEN** the selection is explicit only, the JSON has no graph fields, and `--explicit-only` keeps the same approval digest

#### Scenario: REG-003-06 Keep explicit selection with a broken graph

- **GIVEN** a committed graph that is invalid
- **WHEN** the operator previews `vt verify --changed --explicit-only`
- **THEN** the explicit selection is shown and the output says the dependency graph was not used

#### Scenario: REG-003-07 Compare the commit that repairs the graph

- **GIVEN** a graph that is invalid at the base revision and valid at the head revision
- **WHEN** the operator runs `vt diff` or previews `vt verify --changed`
- **THEN** the head graph is used, the base graph is ignored with a warning, and the command succeeds

#### Scenario: REG-003-08 Share traversals of files in the same modules

- **GIVEN** many changed files, some in the same modules, some in overlapping modules, on a graph with cycles
- **WHEN** vt traces them through reverse dependencies
- **THEN** files in the same modules share one traversal, each traversal keeps only the modules it reached, and every predecessor and distance equals that of a separate full traversal per file

#### Scenario: REG-003-09 Match names with brackets

- **GIVEN** a graph with the paths `app/[id]/page.tsx` and `app/[...slug]/**`
- **WHEN** a file below one of those folders changes
- **THEN** vt matches the folder by its literal name and infers the criteria of its dependents
