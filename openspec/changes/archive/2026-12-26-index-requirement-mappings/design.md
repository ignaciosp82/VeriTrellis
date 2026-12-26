## Decision

Build an ordered index per document at load time. Keep the original documents for edits and preserve validation order even on malformed inputs.

## Validation

- Check duplicates, task provenance, invalid IDs and multi-file order.
- Benchmark lookup and index costs and verify the full suite.
