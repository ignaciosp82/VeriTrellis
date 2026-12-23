# Proposal

## Why

A review of the reusable profile work merged for v0.11.0 (#135, #136, #137) found defects that would reach users of the new settings. A Docker check on main also failed once, probably because the engine was slow to answer.

## What Changes

- A grouped Go test that calls `t.Attr` no longer turns the whole group into `ERROR`.
- Reusable Go profiles with a timeout of 10 minutes or more are no longer cut short by the default limit of `go test`.
- `vt suggest` and mapping proposals recognize tests that a `match_prefix` covers instead of asking for another profile.
- The Docker probe waits 20 seconds instead of 5 and says when the engine did not answer in time.
- The self-verification summary counts selectors outside every scope as checks without a profile.

## Capabilities

### New Capabilities

### Modified Capabilities

- `safe-execution` covers informational Go events, long Go timeouts and slow Docker engines.
- `test-suggestions` covers reusable scopes in suggestions and proposals.

## Impact

Grouped Go results, reusable Go commands, test inventory, mapping proposals, the Docker probe and `scripts/self_verify.py`. Commands and evidence of profiles with timeouts under 600 seconds stay the same.
