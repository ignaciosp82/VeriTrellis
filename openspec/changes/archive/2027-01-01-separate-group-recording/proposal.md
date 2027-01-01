## Why
A group must belong to its approved selection before launching. The existing execution function also owns SQLite publication (#210).
## What Changes
Validate membership before dispatch and separate execution and per-check attribution from transactional recording.
## Impact
Preserve CLI, MCP, approval digests, SQLite schema, transaction duration semantics and evidence identities.
