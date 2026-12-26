## Why

A nested Requirements section could disappear during import (#224). [#228](https://github.com/ignaciosp82/VeriTrellis/issues/228)

## What Changes

Stage e3f08ab from #225 against v0.11.0. Keep subsequent performance work out of the patch. Roll back by restoring the previous binary and review the import preview before applying.

## Capabilities

Existing specifications apply without changes to observable behavior.

## Impact

Release packaging and downstream verification.
