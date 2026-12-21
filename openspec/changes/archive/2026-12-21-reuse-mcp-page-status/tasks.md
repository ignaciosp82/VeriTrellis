## 1. Status token
- [x] 1.1 `project.ReadOnlyStatusToken`: revision, configuration and mapping bytes, requirement rows, evidence watermark, profile executables and environment; empty for a dirty worktree

## 2. MCP paging
- [x] 2.1 Keep the status of a first page as a bounded, expiring snapshot named in the cursor
- [x] 2.2 Reuse it for later pages only while the token is unchanged; otherwise evaluate as before

## 3. Validation and documentation
- [x] 3.1 `TestStatusPagesEvaluateOncePerSnapshot`, `TestStatusPagesReevaluateChangedInputs`, `TestStatusPagesWithoutToken`, `TestStatusPagesBoundSnapshots`: evaluation counts, filtered and unfiltered order, evidence changes within a commit, changed earlier pages, revision changes, eviction and expiry
- [x] 3.2 `TestReadOnlyStatusToken`: stable token; changes with manual evidence, a new commit, a reimport and a configuration edit; none for a dirty worktree
- [x] 3.3 Measure sequential and filtered paging on 1,000 requirements
- [x] 3.4 Map MCP-004-03 and add its profiles
- [x] 3.5 Document snapshot reuse in docs/cli/mcp.md
- [x] 3.6 Merge the delta into openspec/specs and archive the change
