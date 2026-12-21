## MODIFIED Requirements

### Requirement: REG-003 Infer affected checks through a dependency graph

When `impact.graph` is configured, VeriTrellis SHALL trace changed files through reverse dependencies of the versioned graph, report each reached criterion once as an inferred candidate with its dependency path and origin, keep inferred candidates distinct from explicit links, and never report a file outside the graph as unaffected.

#### Scenario: REG-003-08 Share traversals of files in the same modules

- **GIVEN** many changed files, some in the same modules, some in overlapping modules, on a graph with cycles
- **WHEN** vt traces them through reverse dependencies
- **THEN** files in the same modules share one traversal, each traversal keeps only the modules it reached, and every predecessor and distance equals that of a separate full traversal per file
