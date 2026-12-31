## Why
A binary UID can evade text lookup and incomplete comparisons can hide changed evidence under a reused UID.

## What Changes
Reject binary aliases and compare the complete exported record on repeat imports. Preserve local legacy records whose context was reconstructed at export.

## Impact
Signed export, preview, import and internal history validation. No schema changes.

Check committed import policy, reject invalid record sets before export and prevent lossy snapshot text serialization.
