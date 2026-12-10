## Why

Some criteria require a person's judgment. They must remain visible in the
conformity calculation and retain a review history.

## What Changes

- Declare manual criteria in the project's YAML mappings.
- Record a review with `vt evidence add-manual`.
- Use current manual reviews in status and show their history by criterion.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `evidence`: declare, record and evaluate manual reviews.

## Impact

Mapping configuration, the evidence CLI and a SQLite migration. This change
does not add implementation metadata or change how automated checks run.
