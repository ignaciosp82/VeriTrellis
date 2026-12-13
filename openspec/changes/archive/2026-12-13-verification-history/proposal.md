## Why

Operators need to see when a requirement's checks started failing or recovered across verification attempts, including retries on the same revision.

## What Changes

- Add `vt history [--format text|json] <requirement-id>` for a chronological requirement history.
- Show automated checks and manual reviews with their stored results and the preceding result for the same check or criterion.

## Capabilities

### Modified Capabilities

- `verification-reporting`
