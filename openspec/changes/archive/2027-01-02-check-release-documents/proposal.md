## Why
A blank source license passed both packaging and smoke checks. TAR extraction masked incorrect permissions and dependency listing required Git metadata in some source exports.
## What Changes
Validate source license content and TAR modes. Disable VCS stamping during notice enumeration as in the build.
## Impact
DST-004 release tooling only. No CLI, SQLite or wire format changes.
