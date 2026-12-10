## Decisions

- Recognize configured `.kiro/specs/<name>/requirements.md` and `bugfix.md`.
- Qualify requirements by source path. Within a feature requirement, use
  Kiro's requirement and criterion numbers, for example criterion `1.2`.
- Keep expected and unchanged bug behavior in separate groups. Current
  defective behavior is descriptive and is outside the conformity calculation.
- Preserve explicit dotted IDs. For unnumbered bugfix bullets, use their
  position within the expected or unchanged section.
