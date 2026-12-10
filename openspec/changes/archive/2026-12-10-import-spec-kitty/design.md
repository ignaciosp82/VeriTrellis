## Decisions

- Dispatch configured `kitty-specs/<slug>/spec.md` before Spec Kit detection.
- Reuse the shared Spec Kit-style reader for legacy story documents.
- Read FR, NFR and C rows in the corresponding mission tables. Capture named
  scenario headings and their bodies under the mission's scenario section.
- Qualify top-level IDs by source path. Keep declared IDs unchanged as
  fragments and use the scenario section number when there is no explicit ID.
- Keep scenarios under their source section and avoid inferring FR coverage.
