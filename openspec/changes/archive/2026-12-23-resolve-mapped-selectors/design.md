# Design

## Context

Named profiles bind one selector throughout planning, approval and evidence matching. The same criterion may map to more than one test.

## Goals / Non-Goals

Allow mapping-only additions under an approved runner prefix. Keep explicit profiles and per-test exceptions. Leave grouped execution, discovery and skill changes to later issues.

## Decisions

- Add optional literal `match_prefix` to a reusable group. Select only criterion mappings. Exact bindings take precedence. Check prefix and runner grammar before constructing a concrete profile named `group:selector`.
- Sort candidates. Without a single match, require a concrete name or a unique group for a single preview. For batches, resolve overlaps with an explicit named check. Keep selectors outside all configured scopes visible as exclusions.
- Reuse the existing approval and evidence identity, including the concrete profile, selector and argv. Evaluate errors only for the selected scope so unrelated ambiguity cannot block changed-only runs.

## Risks / Trade-offs

Prefix scope limits accidental matches in mixed projects. Reject unsafe paths, flags and ambiguous generated names. Avoid invoking tools during matching. Additional mapping reads apply only to projects opting into matching.
