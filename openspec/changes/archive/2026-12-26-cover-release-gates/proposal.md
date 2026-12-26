## Why

The cross-package baseline in #201 missed the standalone gate CLI and reconstruction of historical criteria. A wrong comparison can approve a release without proof or block a valid revision.

## What Changes

Exercise policy output and exit codes, then verify how a changed criterion affects release assessment when its prior definition is available or missing (#222).

## Capabilities

The existing GAT-001, GAT-002 and REL-003 requirements apply unchanged.

## Impact

Go tests only. No CLI, storage, policy or evidence format changes.
