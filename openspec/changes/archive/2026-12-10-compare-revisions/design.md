## Decisions

- Resolve a base from `--base`, `[git].base_revision` or the first parent.
  Require it to be an ancestor of the current clean revision.
- Compute file impact using explicit links, requirement source paths and mapping
  paths. A renamed file is represented by its old and new paths. Unmatched
  changes remain unknown and do not imply that anything else is unaffected.
- Reconstruct the approved plan for both commits. Compare the latest result
  with each matching fingerprint. A pass-to-fail transition is a regression.
  Missing, skipped, indeterminate, removed and incomparable cases are distinct.
- Require approval of the ordered changed-check batch. Execute sequentially
  with the existing approval and isolation checks, then report classifications.
