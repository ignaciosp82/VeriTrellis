## 1. Queries
- [x] 1.1 Add `summary` to `get_project_status` and `list_requirements`
- [x] 1.2 Paginate `list_requirements` with `limit`, `total` and a revision-bound cursor

## 2. Validation and documentation
- [x] 2.1 Unit tests for paging and cursor rejection in `internal/localmcp`
- [x] 2.2 Extend the MCP integration check with summary counts, a page and a foreign cursor
- [x] 2.3 Map MCP-003 in specs/test-mappings.yaml and add a verification profile
- [x] 2.4 Document the inputs in docs/cli/mcp.md, docs/architecture.md, the agent skill reference and DESIGN.md
- [x] 2.5 Merge the delta into openspec/specs and archive the change
