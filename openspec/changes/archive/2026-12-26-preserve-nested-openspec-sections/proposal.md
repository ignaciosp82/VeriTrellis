## Why

OpenSpec 2.4.2 accepts a Requirements section below level two. VeriTrellis skips its entire subtree, risking false retirements on reimport ([#224](https://github.com/ignaciosp82/VeriTrellis/issues/224)).

## What Changes

Track heading depth when entering and leaving the section. Keep sibling notes out of the import.

## Capabilities

### Modified Capabilities

- requirements-import

## Impact

OpenSpec imports and reimports. Existing preview and approval rules apply.
