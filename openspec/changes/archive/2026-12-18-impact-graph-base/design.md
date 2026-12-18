## Decisions

- **Base graph only adds edges.** The base graph is merged so that a dependency removed by the change still propagates. When it is invalid it cannot contribute reliable edges, so it is treated like a missing base graph and named in a warning. The head graph decides validity, as the head is what will be verified.
- **Explicit-only stays independent of the graph.** `CompareExplicitRevisions` reuses the lenient mode that reports already use: a graph problem is recorded in `impact_issue` and impact falls back to explicit links, then inferred plans are dropped.
- **Visible, not silent.** The warning appears in `vt diff` text and JSON, the `vt verify --changed` preview and the Markdown report.
