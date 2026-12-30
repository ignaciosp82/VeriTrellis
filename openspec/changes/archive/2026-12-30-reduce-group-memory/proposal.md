## Why
Large grouped writes and full history reads allocate temporary data proportional to the number of cases (#248, #249).

## What Changes
Reduce temporary allocations, benchmark grouped writes and link validation and compare the tagged short-key prototype (#247).

## Impact
Internal storage only. Preserve schema 16 by default.
