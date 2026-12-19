## Context

Both tools read `project.ReadOnlyStatus`, which lists requirements ordered by source, line and ID. The MCP Go SDK puts the typed result in `structuredContent` and, when the handler sets no content, a compact JSON copy in a text block.

## Decisions

- **Summary is a view, not a new query.** A shared `requirementView` drops criteria, files and tasks with `omitempty`. Counts come from the same status, so they match `vt status`. Full data stays in `get_requirement_details`.
- **Full status stays the default.** DESIGN 13.15 keeps removing the full query out of scope, so `get_project_status` only gains `summary`. Its description tells agents to prefer it on large projects.
- **Paginate `list_requirements` by default.** A list tool is where agents expect pages, and 50 requirements bounds the response while fitting most projects in one page. `total` and `next_cursor` make a partial page evident.
- **Cursor contents.** Base64url JSON with a version, the revision, the state filter, the offset and a SHA-256 fingerprint of the IDs already returned. The server rejects a cursor whose revision or filter differs, or whose fingerprint no longer matches the filtered list up to the offset (for example after new evidence or an import changed which requirements match without a commit). Clients restart from the first page.
- **Text content.** The MCP specification recommends a serialized copy of structured content for clients that read only text, and clients such as Claude Code read it. Replacing it with a short note would hide the data from them, so the fallback stays; summary and pagination bound both copies.

## Risks

- A client that ignores `next_cursor` sees only the first 50 requirements of a larger project. The tool description and the agent skill reference say to follow the cursor.
