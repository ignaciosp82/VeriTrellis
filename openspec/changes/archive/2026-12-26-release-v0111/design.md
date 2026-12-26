## Decision

Stage e3f08ab from #225 against v0.11.0. Keep subsequent performance work out of the patch. Roll back by restoring the previous binary and review the import preview before applying.

## Validation

- Build six candidate archives and verify the checksum manifest.
- Run the host smoke tests and compare nested imports.
- Validate the published candidate and stable release, refresh pilots and archive.
