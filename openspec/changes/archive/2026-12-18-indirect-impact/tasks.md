## 1. Graph
- [x] 1.1 Add `impact.graph` to the configuration and validate it
- [x] 1.2 Load and validate version 1 graphs from Git at base and head, and merge them
- [x] 1.3 Traverse reverse dependencies with cycle protection and shortest deterministic paths

## 2. Impact
- [x] 2.1 Mark inferred criteria from reached anchors in `compareRevisions` and `AffectedRequirements`
- [x] 2.2 Report unknown reasons, inferred lists and check impact origin in JSON and text
- [x] 2.3 Select inferred plans in `vt verify --changed`, add `--explicit-only` and the subset summary
- [x] 2.4 Show inferred impact in `vt report` and the MCP tool

## 3. Validation and documentation
- [x] 3.1 Add `examples/impact-graph` with a cycle, a shared dependency and an unlinked file
- [x] 3.2 Test each REG-003 and MCP-002 scenario and compare the selection with `--all`
- [x] 3.3 Document CLI pages, configuration, README, ROADMAP 13.8 and site EN/ES
- [x] 3.4 Map the scenarios in specs/test-mappings.yaml with profiles in specs/verification.toml
- [x] 3.5 Merge the deltas into openspec/specs and archive the change
