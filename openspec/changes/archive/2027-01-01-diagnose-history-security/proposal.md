## Why
Operators need to distinguish unavailable controls from verified local checks (#165). A binary run alias can also mislead diagnostics.
## What Changes
Add read-only history security diagnostics and a structured shared audit contract. Reject malformed run identities.
## Impact
New CLI report, shared provider contract and documentation. No schema migration or remote backend.
