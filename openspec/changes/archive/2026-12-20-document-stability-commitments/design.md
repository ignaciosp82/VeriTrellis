## Context

The commitments describe behavior that already exists, checked in the code before writing them:

- Write commands (`vt init`, `vt requirements import`, `vt verify`, `vt evidence add-manual`, `vt evidence import`) run `migrate` inside one `BEGIN IMMEDIATE` transaction. Read commands and MCP open the database read-only and branch on `user_version`. A newer `user_version` fails with `unsupported schema version`.
- `veritrellis.toml` is decoded without `DisallowUnknownFields`, so unknown keys are ignored. Test mappings (`KnownFields`), gate policies and the dependency graph reject unknown fields.
- Exit codes: `vt gate` 0/1/2/3, every other command 0/1.
- The evidence bundle manifest carries `schema: veritrellis.evidence/v1`.

## Decisions

- **One guide, linked everywhere.** The promises live in `docs/stability.md` rather than on each command page, so a reviewer can read them in one place before v1.0.0.
- **Semantic Versioning from v1.0.0.** Minor releases only add; removals wait for a major release after a deprecation in a minor. Before v1.0.0 a minor may still break, with release notes, but the database and bundle rules already hold.
- **JSON and exit codes are the machine interface.** Text, Markdown, HTML and badge messages may change in any release. JSON fields are additive; consumers ignore unknown fields and treat unknown enumeration values as unknown, never as success.
- **Database is local state.** The promise is the upgrade path (forward only, transactional, evidence kept, every 1.x reads every earlier 1.x), not the table layout. Sharing goes through evidence bundles.
- **Document, don't change, the lenient `veritrellis.toml`.** Rejecting unknown keys would break configurations that a newer release wrote; the guide recommends pinning the vt version in CI instead.
- **Machine-checked inventory.** Listing commands, MCP tools, schema version, bundle schema and release targets in the guide and checking them in the existing `cli-reference` profile makes any new surface a visible change to the stability page.
- **Pending work stays out.** #55 and #56 are named as not yet covered and join the inventory when they ship.
