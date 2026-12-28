## Why

#153 needs offline persistence for normalized attempts without changing existing consumers. A provider tested only in memory cannot establish SQLite rollback or isolation.

## What Changes

Add project-scoped SQLite history storage and bounded reads. Record actual verification groups under their invocation ID in the existing evidence transaction. Preserve existing readers and data.

## Capabilities

### Modified Capabilities

- evidence: Store and retrieve normalized attempts locally.

## Impact

New additive database schema in the existing file. No network or new configuration. Historical records without run facts are handled separately in #154.
