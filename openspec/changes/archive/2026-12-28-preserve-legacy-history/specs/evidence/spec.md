## ADDED Requirements

### Requirement: EVD-020 Preserve legacy evidence during SQLite upgrades

A write upgrade SHALL retain original evidence and manual decisions without inferring unavailable run boundaries, preserving compatibility with supported read-only schemas.

#### Scenario: EVD-020-01 Preserve existing facts

- **WHEN** a legacy database with recorded evidence, reviews and scan details upgrades
- **THEN** the original identifiers, timestamps, origins, scope, results and details remain accessible and unavailable run and process identifiers are null

#### Scenario: EVD-020-02 Recover an interrupted upgrade

- **WHEN** a write fails during migration
- **THEN** reopening retains the old schema and data, retry succeeds and unsupported newer schemas remain untouched

#### Scenario: EVD-020-03 Link only known observations

- **WHEN** migrating existing normalized runs or recording new local evidence
- **THEN** link only unambiguous observed cases and retain unrelated or imported records without guessed associations
