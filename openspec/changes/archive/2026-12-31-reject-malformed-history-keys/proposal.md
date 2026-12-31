## Why
The snapshot reader can hide dangling definition references and coerce binary fact identities to strings.

## What Changes
Reject orphaned references and non-text fact keys before decoding. Test both independent and cached reads.

## Impact
Malformed SQLite history is rejected. No schema change.

Also enforce the single bundle UID namespace against both stored evidence kinds during import and preview.
