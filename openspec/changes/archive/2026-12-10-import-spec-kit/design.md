## Decisions

- Recognize configured `spec.md` files with the Spec Kit feature heading and
  functional requirements section. Other Markdown keeps its existing behavior.
- Qualify requirement references as `<source>#<id>` to avoid collisions between
  features. Keep the original FR identifier as the fragment.
- Keep each story's numbered scenarios with that story. Keep numbered SC
  entries together under feature success criteria. FR items remain separate
  because the standard template does not link them to scenarios.
- Use the source's story and scenario numbers as local identifiers.
