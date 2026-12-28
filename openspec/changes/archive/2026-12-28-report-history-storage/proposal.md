## Why

#156 requires users to distinguish repeated history, encoded storage and the size of the whole database without inferring synchronization from local completion.

## What Changes

Add project-scoped, read-only `vt history status` and `vt history stats` with text and JSON output.

## Capabilities

### Modified Capabilities

- evidence: Describe local history storage and report unavailable synchronization metrics.

## Impact

New CLI forms, no schema writes or remote provider. Existing requirement IDs matching subcommands remain accessible using `--`.
