## Why
A request ID must not bypass the corresponding opt-in or make approvals transferable across workspaces (#204).
## What Changes
Filter MCP request reads by the session and current project permissions. Bind approval to the workspace and reviewed request. Recheck before claiming.
## Impact
Existing request rows remain readable from the human CLI. Pending approvals require a fresh review after upgrade.
