## Decisions

- Reuse `vt report --base` and its clean HEAD and ancestor checks. The summary compares endpoints.
- Group automated check and manual review changes by requirement and count observations by classification. Omit unchanged decisive outcomes. Show missing or incomparable evidence explicitly.
- Use context-compatible evidence for regression and recovery claims. Keep observed outcomes distinct from current requirement status.
- Use fixed fragments based on evidence kind and ID. Markdown and HTML link to rows in the same report. JSON exposes the same fragments and evidence IDs.
