## Decision

Index glob patterns by the complete literal prefix. Check every ancestor including the path itself and the empty prefix. Retain the existing matcher, exact matches and deterministic traversal order.

## Validation

- Compare indexed membership against a full scan including overlaps and zero-directory matches.
- Measure all three impact layouts and verify traversal parity.
