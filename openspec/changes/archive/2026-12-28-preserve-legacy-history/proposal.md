## Why

#154 must preserve the information recorded before normalized SQLite history without fabricating historical runs or changing gate eligibility.

## What Changes

Add optional relations from automated evidence to known observations and expose compatible projections for existing evidence and manual reviews. Keep missing facts unknown.

## Capabilities

### Modified Capabilities

- evidence: Migrate legacy local history transactionally.

## Impact

Schema 14 is additive. Reads keep supporting older versions. No network, bundle format changes or new flags.
