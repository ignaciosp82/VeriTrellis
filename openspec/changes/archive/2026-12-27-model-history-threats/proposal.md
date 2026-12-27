## Why

A shared history can affect release decisions even when its storage operator is untrusted. Issue #158 needs explicit limits before the local schema and provider contract become stable.

## What Changes

Document the trust boundaries, policy-specific threat controls, residual risks, failure handling and negative test cases for history. Link them from the architecture.

## Capabilities

### New Capabilities

None. Policy implementation and provider testing remain future work.

### Modified Capabilities

None. Retain the signed bundle rules in EVD-008.

## Impact

Design documentation only. No configuration, execution, persistence or trust changes.
