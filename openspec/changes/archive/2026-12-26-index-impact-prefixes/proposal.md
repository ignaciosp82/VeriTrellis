## Why

Thousands of patterns share the first path segment. Checking every pattern for each file dominates impact analysis. [#226](https://github.com/ignaciosp82/VeriTrellis/issues/226)

## What Changes

Index glob patterns by the complete literal prefix. Check every ancestor including the path itself and the empty prefix. Retain the existing matcher, exact matches and deterministic traversal order.

## Capabilities

Existing specifications apply without changes to observable behavior.

## Impact

In-memory lookups only. No configuration or storage migration.
