## Why

Equivalent scope replays can fail after restoration. JSON replacement of invalid UTF-8 can collapse distinct inputs. #151 and #152 need consistent object identities and explicit provider guarantees before #153.

## What Changes

Normalize scope replay, frame immutable objects by project, kind and schema, and separate read, publish and optional synchronization contracts. Document persistence ownership under #211.

## Capabilities

### Modified Capabilities

- evidence: Validate canonical identities and provider operations.

## Impact

Internal model, test provider, verification and architecture documentation only. Existing SQLite and bundle formats remain unchanged.
