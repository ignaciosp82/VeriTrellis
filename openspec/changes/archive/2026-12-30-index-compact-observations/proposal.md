## Why
Repeated full reads rebuild the same process ownership and case indexes (#249).

## What Changes
Index result positions after full validation of a compact template. Preserve independently owned snapshots and validate each attempt and every SQL link.

## Impact
Internal reader only. No schema or CLI changes.
