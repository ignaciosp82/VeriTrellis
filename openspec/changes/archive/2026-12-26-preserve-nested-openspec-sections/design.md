## Decision

Use the section depth as the boundary for the existing streaming parser. A peer or shallower heading ends the active section. A deeper heading named Requirements inside a requirement remains content of that section. Detect Purpose outside Requirements so complete specs retain the empty-scenario rule.

## Risks

A newly recognized requirement can collide with an existing ID. Preserve conflict diagnostics and review the preview before applying. The parser needs no second scan or document tree.
