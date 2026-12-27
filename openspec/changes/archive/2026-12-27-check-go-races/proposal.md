## Why

Issue #207 adds data race detection before concurrent history work. The portable CI matrix disables CGO.

## What Changes

Add a separate Linux amd64 job using GCC and CGO. Preserve output and propagate test failures. Document local reproduction, diagnostics and timing review.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. CI-only checks exercise existing behavior.

## Impact

CI runtime and diagnostic artifacts. No changes to portable builds, runtime or branch protections.
