## Decisions

- Define tasks by stable ID in configured mapping files. Each task has a title,
  optional project-relative source and explicit implementation paths.
- Reference task IDs at requirement or criterion level. Preserve declaration
  and link provenance. Reject unknown IDs and duplicate declarations.
- Treat task source, mapping and implementation paths as potential impact.
  Task links do not satisfy criteria or change verification evidence.
- Keep mappings in project configuration. External task synchronization is
  outside this change.
