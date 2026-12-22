## Why

A criterion without tests stays pending even when a suitable test exists. Issue #54 (DESIGN 13.4, milestone v0.10.0) asks for ranked suggestions with a rationale, a mapping preview and a recorded decision, starting with a deterministic local provider.

## What Changes

- The new command `vt suggest` ranks local tests for criteria without tests, and reviews, accepts or dismisses one.
- The optional setting `suggestions.provider` accepts only `local`.
- `vt requests --all` also lists these decisions.

## Capabilities

### New Capabilities

- test-suggestions: ranked local suggestions and recorded decisions (SUG-001).

### Modified Capabilities

None.

## Impact

`internal/project`, `cmd/vt`, the agent skill, documentation. No database change beyond schema 12.
