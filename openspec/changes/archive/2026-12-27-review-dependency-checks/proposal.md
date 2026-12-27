## Why

Issue #208 asks which CI checks examine VeriTrellis itself and which only exercise scanner behavior. Scanner outages and findings require different responses.

## What Changes

Inventory existing checks, verify Go module downloads and run a deterministic classification check with the existing scanner and fixtures.

## Capabilities

### New Capabilities

None. CI maintenance only.

### Modified Capabilities

None. No changes to vt evidence, policy or adapters.

## Impact

An independent Linux workflow uses the existing Go tool module and fixture modules. Additional security capabilities remain under #61.
